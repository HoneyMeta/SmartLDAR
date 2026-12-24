import { t } from './i18n'

// Translate every value of a label map once at load (switching the language reloads the page).
const tr = (m: Record<string, string>) => Object.fromEntries(Object.entries(m).map(([k, v]) => [k, t(v)]))

// Display labels of enumerated values.
export const enumLabels: Record<string, string> = tr({
  // components (HJ 1230 type codes in brackets)
  pump: '泵（P）', compressor: '压缩机（Y）', agitator: '搅拌器（A）', valve: '阀门（V）', relief: '泄压设备（R）',
  sampling: '取样连接系统（S）', open_ended: '开口阀或开口管线（O）', flange: '法兰（F）', connector: '连接件（C）', other: '其他（Q）',
  // media
  gas: '气体/蒸气', light_liquid: '挥发性有机液体（轻液）', heavy_liquid: '其他液体（重液）',
  // industries
  refining: '石油炼制', petrochemical: '石油化工', resin: '合成树脂',
  // unit status
  running: '运行', stopped: '停运', retired: '拆除',
  // detection
  periodic: '定期检测', initial: '初始检测', nonroutine: '非常规检测', retest: '复测', visual: '目视检查',
  instrument: '仪器检测', ogi: '红外成像',
  direct: '仪器直连', file: '仪器文件导入', manual: '手工录入', import: '表格导入',
  // tasks / plans
  draft: '草稿', released: '已下达', closed: '已关闭', open: '待处理', in_progress: '进行中', done: '已完成', cancelled: '已取消',
  // repairs
  attempted: '已尝试维修', repaired: '已修复', delayed: '延迟修复', requested: '待审批', approved: '已批准', rejected: '已驳回',
  // runs
  provisional: '暂估', annual: '年度',
  // checks
  prep: '检测前准备', zero_span: '零点与示值误差', drift: '漂移核查',
  FID: 'FID', PID: 'PID',
  in_service: '在用', repair: '维修中',
  agency: '检测机构', enterprise: '企业',
  add: '新增', modify: '修改', remove: '移除', mixed: '综合', submitted: '已提交', applied: '已生效',
  vent_line: '备用排空管线', breather_valve: '呼吸阀', emergency_relief: '紧急泄压阀', exhaust_duct: '正压废气输送管道',
  // exemption from detection (params.ExemptReasons)
  negative_pressure: '负压状态', sealless: '无（低）泄漏设备', seal_monitoring: '密封失效检测和报警', unmeasurable: '浸入、埋地或保温无法测量',
  vapor_collection: '废气收集处理', other_measure: '其他等效措施', low_voc_liquid: 'VOCs 低于 10% 的液体', short_contact: '一年接触不超过 15 日',
  expec3100: 'EXPEC 3100（WiFi）', thb8021: 'THB8021（蓝牙）', tva2020: 'TVA2020（经典蓝牙）', phx42: 'phx42（经典蓝牙）',
})

export const roleLabels: Record<string, string> = tr({
  admin: '系统管理员', manager: '项目经理/LDAR 管理员', archivist: '建档员', detector: '检测员', qc: '质控审核员',
  repairer: '维修人员', reporter: '报告编制人', viewer: '只读', client: '企业门户',
})

export const standardLabels: Record<string, string> = tr({
  GB31570: 'GB 31570 石油炼制', GB31571: 'GB 31571 石油化学', GB31572: 'GB 31572 合成树脂', GB37822: 'GB 37822 VOCs 无组织',
  GB37823: 'GB 37823 制药', GB37824: 'GB 37824 涂料油墨胶粘剂', GB39728: 'GB 39728 陆上石油天然气开采',
})

export function label(v: unknown) {
  if (v === null || v === undefined || v === '') return ''
  const s = String(v)
  return enumLabels[s] ?? standardLabels[s] ?? s
}

export const componentLetter: Record<string, string> = {
  pump: 'P', compressor: 'Y', agitator: 'A', valve: 'V', relief: 'R', sampling: 'S', open_ended: 'O', flange: 'F', connector: 'C', other: 'Q',
}
