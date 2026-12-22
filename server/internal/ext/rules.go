package ext

import (
	"fmt"
	"unicode/utf8"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/parser"
	"github.com/expr-lang/expr/vm"

	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
)

// Rules are expr expressions over the fields of one row. The environment has only the row's
// scalar fields (no references, lists or JSON), typed by their zero values; the program must be
// a boolean. Builtins are limited to len, trim, lower and upper; operators such as contains,
// startsWith, endsWith and in are allowed. Member access, closures (predicates), variables,
// ranges, regular expressions and calls are refused.

var ruleBuiltins = []string{"len", "trim", "lower", "upper"}

// ruleEnv returns the fields a rule on e may use, with the zero value of each type.
func ruleEnv(e *meta.Entity) map[string]any {
	env := map[string]any{}
	for _, f := range e.Fields {
		if ruleForbidden(e, f) {
			continue
		}
		switch f.Type {
		case meta.Int, meta.Num:
			env[f.Name] = float64(0)
		case meta.Bool:
			env[f.Name] = false
		case meta.Text, meta.LongText, meta.Date, meta.Enum:
			env[f.Name] = ""
		}
	}
	return env
}

type ruleCheck struct {
	err   string
	nodes int
}

func (v *ruleCheck) Visit(n *ast.Node) {
	v.nodes++
	if v.err != "" {
		return
	}
	switch x := (*n).(type) {
	case *ast.PredicateNode, *ast.PointerNode, *ast.VariableDeclaratorNode, *ast.SequenceNode:
		v.err = "不支持闭包、变量或多条语句"
	case *ast.MemberNode, *ast.ChainNode, *ast.SliceNode:
		v.err = "不支持成员访问或切片"
	case *ast.CallNode:
		v.err = "不支持函数调用"
	case *ast.MapNode, *ast.PairNode, *ast.BytesNode:
		v.err = "不支持字典或字节常量"
	case *ast.ArrayNode:
		if len(x.Nodes) > maxInList {
			v.err = fmt.Sprintf("列表最多 %d 项", maxInList)
		}
	case *ast.BinaryNode:
		switch x.Operator {
		case "..", "matches", "|", "??":
			v.err = "不支持运算符 " + x.Operator
		}
	case *ast.BuiltinNode:
		ok := false
		for _, b := range ruleBuiltins {
			if x.Name == b {
				ok = true
			}
		}
		if !ok {
			v.err = "不支持函数 " + x.Name
		}
	}
}

// compileRule checks and compiles a rule for entity e (with its extension fields).
func compileRule(e *meta.Entity, r RuleDef) (*vm.Program, error) {
	if r.When == "" {
		return nil, fmt.Errorf("表达式不能为空")
	}
	if utf8.RuneCountInString(r.When) > maxRuleSource {
		return nil, fmt.Errorf("表达式最多 %d 个字符", maxRuleSource)
	}
	tree, err := parser.Parse(r.When)
	if err != nil {
		return nil, fmt.Errorf("表达式无法解析")
	}
	v := &ruleCheck{}
	ast.Walk(&tree.Node, v)
	if v.err != "" {
		return nil, fmt.Errorf("%s", v.err)
	}
	if v.nodes > maxRuleNodes {
		return nil, fmt.Errorf("表达式太复杂（最多 %d 个节点）", maxRuleNodes)
	}
	env := ruleEnv(e)
	var names []string
	ast.Walk(&tree.Node, identVisitor(func(name string) { names = append(names, name) }))
	for _, n := range names {
		if _, ok := env[n]; !ok {
			if f, known := e.Field(n); known && ruleForbidden(e, f) {
				return nil, &forbiddenRef{n}
			}
			return nil, fmt.Errorf("字段不存在或不能在规则里使用：%s", n)
		}
	}
	opts := []expr.Option{expr.Env(env), expr.AsBool(), expr.DisableAllBuiltins(), expr.MaxNodes(maxRuleNodes)}
	for _, b := range ruleBuiltins {
		opts = append(opts, expr.EnableBuiltin(b))
	}
	prog, err := expr.Compile(r.When, opts...)
	if err != nil {
		return nil, fmt.Errorf("表达式无法编译（须为布尔值，只能用本条记录的字段）")
	}
	return prog, nil
}

// forbiddenRef is a rule that references a forbidden field.
type forbiddenRef struct{ field string }

func (e *forbiddenRef) Error() string {
	return "规则不能引用判定或期限相关字段：" + e.field
}

type identVisitor func(string)

func (f identVisitor) Visit(n *ast.Node) {
	if id, ok := (*n).(*ast.IdentifierNode); ok {
		f(id.Value)
	}
}

// ruleEval wraps a compiled rule for meta.
func ruleEval(prog *vm.Program) func(map[string]any) (bool, error) {
	return func(row map[string]any) (bool, error) {
		out, err := expr.Run(prog, row)
		if err != nil {
			return false, err
		}
		b, ok := out.(bool)
		if !ok {
			return false, fmt.Errorf("not a boolean")
		}
		return b, nil
	}
}
