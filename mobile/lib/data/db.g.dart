// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'db.dart';

// ignore_for_file: type=lint
class $KvEntriesTable extends KvEntries
    with TableInfo<$KvEntriesTable, KvEntry> {
  @override
  final GeneratedDatabase attachedDatabase;
  final String? _alias;
  $KvEntriesTable(this.attachedDatabase, [this._alias]);
  static const VerificationMeta _keyMeta = const VerificationMeta('key');
  @override
  late final GeneratedColumn<String> key = GeneratedColumn<String>(
    'key',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _valueMeta = const VerificationMeta('value');
  @override
  late final GeneratedColumn<String> value = GeneratedColumn<String>(
    'value',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  @override
  List<GeneratedColumn> get $columns => [key, value];
  @override
  String get aliasedName => _alias ?? actualTableName;
  @override
  String get actualTableName => $name;
  static const String $name = 'kv_entries';
  @override
  VerificationContext validateIntegrity(
    Insertable<KvEntry> instance, {
    bool isInserting = false,
  }) {
    final context = VerificationContext();
    final data = instance.toColumns(true);
    if (data.containsKey('key')) {
      context.handle(
        _keyMeta,
        key.isAcceptableOrUnknown(data['key']!, _keyMeta),
      );
    } else if (isInserting) {
      context.missing(_keyMeta);
    }
    if (data.containsKey('value')) {
      context.handle(
        _valueMeta,
        value.isAcceptableOrUnknown(data['value']!, _valueMeta),
      );
    } else if (isInserting) {
      context.missing(_valueMeta);
    }
    return context;
  }

  @override
  Set<GeneratedColumn> get $primaryKey => {key};
  @override
  KvEntry map(Map<String, dynamic> data, {String? tablePrefix}) {
    final effectivePrefix = tablePrefix != null ? '$tablePrefix.' : '';
    return KvEntry(
      key: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}key'],
      )!,
      value: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}value'],
      )!,
    );
  }

  @override
  $KvEntriesTable createAlias(String alias) {
    return $KvEntriesTable(attachedDatabase, alias);
  }
}

class KvEntry extends DataClass implements Insertable<KvEntry> {
  final String key;
  final String value;
  const KvEntry({required this.key, required this.value});
  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    map['key'] = Variable<String>(key);
    map['value'] = Variable<String>(value);
    return map;
  }

  KvEntriesCompanion toCompanion(bool nullToAbsent) {
    return KvEntriesCompanion(key: Value(key), value: Value(value));
  }

  factory KvEntry.fromJson(
    Map<String, dynamic> json, {
    ValueSerializer? serializer,
  }) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return KvEntry(
      key: serializer.fromJson<String>(json['key']),
      value: serializer.fromJson<String>(json['value']),
    );
  }
  @override
  Map<String, dynamic> toJson({ValueSerializer? serializer}) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return <String, dynamic>{
      'key': serializer.toJson<String>(key),
      'value': serializer.toJson<String>(value),
    };
  }

  KvEntry copyWith({String? key, String? value}) =>
      KvEntry(key: key ?? this.key, value: value ?? this.value);
  KvEntry copyWithCompanion(KvEntriesCompanion data) {
    return KvEntry(
      key: data.key.present ? data.key.value : this.key,
      value: data.value.present ? data.value.value : this.value,
    );
  }

  @override
  String toString() {
    return (StringBuffer('KvEntry(')
          ..write('key: $key, ')
          ..write('value: $value')
          ..write(')'))
        .toString();
  }

  @override
  int get hashCode => Object.hash(key, value);
  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      (other is KvEntry && other.key == this.key && other.value == this.value);
}

class KvEntriesCompanion extends UpdateCompanion<KvEntry> {
  final Value<String> key;
  final Value<String> value;
  final Value<int> rowid;
  const KvEntriesCompanion({
    this.key = const Value.absent(),
    this.value = const Value.absent(),
    this.rowid = const Value.absent(),
  });
  KvEntriesCompanion.insert({
    required String key,
    required String value,
    this.rowid = const Value.absent(),
  }) : key = Value(key),
       value = Value(value);
  static Insertable<KvEntry> custom({
    Expression<String>? key,
    Expression<String>? value,
    Expression<int>? rowid,
  }) {
    return RawValuesInsertable({
      if (key != null) 'key': key,
      if (value != null) 'value': value,
      if (rowid != null) 'rowid': rowid,
    });
  }

  KvEntriesCompanion copyWith({
    Value<String>? key,
    Value<String>? value,
    Value<int>? rowid,
  }) {
    return KvEntriesCompanion(
      key: key ?? this.key,
      value: value ?? this.value,
      rowid: rowid ?? this.rowid,
    );
  }

  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    if (key.present) {
      map['key'] = Variable<String>(key.value);
    }
    if (value.present) {
      map['value'] = Variable<String>(value.value);
    }
    if (rowid.present) {
      map['rowid'] = Variable<int>(rowid.value);
    }
    return map;
  }

  @override
  String toString() {
    return (StringBuffer('KvEntriesCompanion(')
          ..write('key: $key, ')
          ..write('value: $value, ')
          ..write('rowid: $rowid')
          ..write(')'))
        .toString();
  }
}

class $TasksTable extends Tasks with TableInfo<$TasksTable, TaskRow> {
  @override
  final GeneratedDatabase attachedDatabase;
  final String? _alias;
  $TasksTable(this.attachedDatabase, [this._alias]);
  static const VerificationMeta _idMeta = const VerificationMeta('id');
  @override
  late final GeneratedColumn<String> id = GeneratedColumn<String>(
    'id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _userIdMeta = const VerificationMeta('userId');
  @override
  late final GeneratedColumn<String> userId = GeneratedColumn<String>(
    'user_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _enterpriseIdMeta = const VerificationMeta(
    'enterpriseId',
  );
  @override
  late final GeneratedColumn<String> enterpriseId = GeneratedColumn<String>(
    'enterprise_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _enterpriseMeta = const VerificationMeta(
    'enterprise',
  );
  @override
  late final GeneratedColumn<String> enterprise = GeneratedColumn<String>(
    'enterprise',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _unitIdMeta = const VerificationMeta('unitId');
  @override
  late final GeneratedColumn<String> unitId = GeneratedColumn<String>(
    'unit_id',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _unitMeta = const VerificationMeta('unit');
  @override
  late final GeneratedColumn<String> unit = GeneratedColumn<String>(
    'unit',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _planMeta = const VerificationMeta('plan');
  @override
  late final GeneratedColumn<String> plan = GeneratedColumn<String>(
    'plan',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _nameMeta = const VerificationMeta('name');
  @override
  late final GeneratedColumn<String> name = GeneratedColumn<String>(
    'name',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _kindMeta = const VerificationMeta('kind');
  @override
  late final GeneratedColumn<String> kind = GeneratedColumn<String>(
    'kind',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant('periodic'),
  );
  static const VerificationMeta _dueOnMeta = const VerificationMeta('dueOn');
  @override
  late final GeneratedColumn<String> dueOn = GeneratedColumn<String>(
    'due_on',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _pointCountMeta = const VerificationMeta(
    'pointCount',
  );
  @override
  late final GeneratedColumn<int> pointCount = GeneratedColumn<int>(
    'point_count',
    aliasedName,
    false,
    type: DriftSqlType.int,
    requiredDuringInsert: false,
    defaultValue: const Constant(0),
  );
  static const VerificationMeta _doneCountMeta = const VerificationMeta(
    'doneCount',
  );
  @override
  late final GeneratedColumn<int> doneCount = GeneratedColumn<int>(
    'done_count',
    aliasedName,
    false,
    type: DriftSqlType.int,
    requiredDuringInsert: false,
    defaultValue: const Constant(0),
  );
  static const VerificationMeta _onServerMeta = const VerificationMeta(
    'onServer',
  );
  @override
  late final GeneratedColumn<bool> onServer = GeneratedColumn<bool>(
    'on_server',
    aliasedName,
    false,
    type: DriftSqlType.bool,
    requiredDuringInsert: false,
    defaultConstraints: GeneratedColumn.constraintIsAlways(
      'CHECK ("on_server" IN (0, 1))',
    ),
    defaultValue: const Constant(true),
  );
  static const VerificationMeta _extraJsonMeta = const VerificationMeta(
    'extraJson',
  );
  @override
  late final GeneratedColumn<String> extraJson = GeneratedColumn<String>(
    'extra_json',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _downloadedAtMeta = const VerificationMeta(
    'downloadedAt',
  );
  @override
  late final GeneratedColumn<DateTime> downloadedAt = GeneratedColumn<DateTime>(
    'downloaded_at',
    aliasedName,
    true,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _serverTimeMeta = const VerificationMeta(
    'serverTime',
  );
  @override
  late final GeneratedColumn<String> serverTime = GeneratedColumn<String>(
    'server_time',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  @override
  List<GeneratedColumn> get $columns => [
    id,
    userId,
    enterpriseId,
    enterprise,
    unitId,
    unit,
    plan,
    name,
    kind,
    dueOn,
    pointCount,
    doneCount,
    onServer,
    extraJson,
    downloadedAt,
    serverTime,
  ];
  @override
  String get aliasedName => _alias ?? actualTableName;
  @override
  String get actualTableName => $name;
  static const String $name = 'tasks';
  @override
  VerificationContext validateIntegrity(
    Insertable<TaskRow> instance, {
    bool isInserting = false,
  }) {
    final context = VerificationContext();
    final data = instance.toColumns(true);
    if (data.containsKey('id')) {
      context.handle(_idMeta, id.isAcceptableOrUnknown(data['id']!, _idMeta));
    } else if (isInserting) {
      context.missing(_idMeta);
    }
    if (data.containsKey('user_id')) {
      context.handle(
        _userIdMeta,
        userId.isAcceptableOrUnknown(data['user_id']!, _userIdMeta),
      );
    } else if (isInserting) {
      context.missing(_userIdMeta);
    }
    if (data.containsKey('enterprise_id')) {
      context.handle(
        _enterpriseIdMeta,
        enterpriseId.isAcceptableOrUnknown(
          data['enterprise_id']!,
          _enterpriseIdMeta,
        ),
      );
    }
    if (data.containsKey('enterprise')) {
      context.handle(
        _enterpriseMeta,
        enterprise.isAcceptableOrUnknown(data['enterprise']!, _enterpriseMeta),
      );
    }
    if (data.containsKey('unit_id')) {
      context.handle(
        _unitIdMeta,
        unitId.isAcceptableOrUnknown(data['unit_id']!, _unitIdMeta),
      );
    }
    if (data.containsKey('unit')) {
      context.handle(
        _unitMeta,
        unit.isAcceptableOrUnknown(data['unit']!, _unitMeta),
      );
    }
    if (data.containsKey('plan')) {
      context.handle(
        _planMeta,
        plan.isAcceptableOrUnknown(data['plan']!, _planMeta),
      );
    }
    if (data.containsKey('name')) {
      context.handle(
        _nameMeta,
        name.isAcceptableOrUnknown(data['name']!, _nameMeta),
      );
    } else if (isInserting) {
      context.missing(_nameMeta);
    }
    if (data.containsKey('kind')) {
      context.handle(
        _kindMeta,
        kind.isAcceptableOrUnknown(data['kind']!, _kindMeta),
      );
    }
    if (data.containsKey('due_on')) {
      context.handle(
        _dueOnMeta,
        dueOn.isAcceptableOrUnknown(data['due_on']!, _dueOnMeta),
      );
    }
    if (data.containsKey('point_count')) {
      context.handle(
        _pointCountMeta,
        pointCount.isAcceptableOrUnknown(data['point_count']!, _pointCountMeta),
      );
    }
    if (data.containsKey('done_count')) {
      context.handle(
        _doneCountMeta,
        doneCount.isAcceptableOrUnknown(data['done_count']!, _doneCountMeta),
      );
    }
    if (data.containsKey('on_server')) {
      context.handle(
        _onServerMeta,
        onServer.isAcceptableOrUnknown(data['on_server']!, _onServerMeta),
      );
    }
    if (data.containsKey('extra_json')) {
      context.handle(
        _extraJsonMeta,
        extraJson.isAcceptableOrUnknown(data['extra_json']!, _extraJsonMeta),
      );
    }
    if (data.containsKey('downloaded_at')) {
      context.handle(
        _downloadedAtMeta,
        downloadedAt.isAcceptableOrUnknown(
          data['downloaded_at']!,
          _downloadedAtMeta,
        ),
      );
    }
    if (data.containsKey('server_time')) {
      context.handle(
        _serverTimeMeta,
        serverTime.isAcceptableOrUnknown(data['server_time']!, _serverTimeMeta),
      );
    }
    return context;
  }

  @override
  Set<GeneratedColumn> get $primaryKey => {id};
  @override
  TaskRow map(Map<String, dynamic> data, {String? tablePrefix}) {
    final effectivePrefix = tablePrefix != null ? '$tablePrefix.' : '';
    return TaskRow(
      id: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}id'],
      )!,
      userId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}user_id'],
      )!,
      enterpriseId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}enterprise_id'],
      )!,
      enterprise: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}enterprise'],
      )!,
      unitId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}unit_id'],
      ),
      unit: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}unit'],
      )!,
      plan: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}plan'],
      )!,
      name: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}name'],
      )!,
      kind: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}kind'],
      )!,
      dueOn: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}due_on'],
      ),
      pointCount: attachedDatabase.typeMapping.read(
        DriftSqlType.int,
        data['${effectivePrefix}point_count'],
      )!,
      doneCount: attachedDatabase.typeMapping.read(
        DriftSqlType.int,
        data['${effectivePrefix}done_count'],
      )!,
      onServer: attachedDatabase.typeMapping.read(
        DriftSqlType.bool,
        data['${effectivePrefix}on_server'],
      )!,
      extraJson: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}extra_json'],
      ),
      downloadedAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}downloaded_at'],
      ),
      serverTime: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}server_time'],
      ),
    );
  }

  @override
  $TasksTable createAlias(String alias) {
    return $TasksTable(attachedDatabase, alias);
  }
}

class TaskRow extends DataClass implements Insertable<TaskRow> {
  final String id;
  final String userId;
  final String enterpriseId;
  final String enterprise;
  final String? unitId;
  final String unit;
  final String plan;
  final String name;
  final String kind;
  final String? dueOn;
  final int pointCount;
  final int doneCount;
  final bool onServer;
  final String? extraJson;
  final DateTime? downloadedAt;
  final String? serverTime;
  const TaskRow({
    required this.id,
    required this.userId,
    required this.enterpriseId,
    required this.enterprise,
    this.unitId,
    required this.unit,
    required this.plan,
    required this.name,
    required this.kind,
    this.dueOn,
    required this.pointCount,
    required this.doneCount,
    required this.onServer,
    this.extraJson,
    this.downloadedAt,
    this.serverTime,
  });
  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    map['id'] = Variable<String>(id);
    map['user_id'] = Variable<String>(userId);
    map['enterprise_id'] = Variable<String>(enterpriseId);
    map['enterprise'] = Variable<String>(enterprise);
    if (!nullToAbsent || unitId != null) {
      map['unit_id'] = Variable<String>(unitId);
    }
    map['unit'] = Variable<String>(unit);
    map['plan'] = Variable<String>(plan);
    map['name'] = Variable<String>(name);
    map['kind'] = Variable<String>(kind);
    if (!nullToAbsent || dueOn != null) {
      map['due_on'] = Variable<String>(dueOn);
    }
    map['point_count'] = Variable<int>(pointCount);
    map['done_count'] = Variable<int>(doneCount);
    map['on_server'] = Variable<bool>(onServer);
    if (!nullToAbsent || extraJson != null) {
      map['extra_json'] = Variable<String>(extraJson);
    }
    if (!nullToAbsent || downloadedAt != null) {
      map['downloaded_at'] = Variable<DateTime>(downloadedAt);
    }
    if (!nullToAbsent || serverTime != null) {
      map['server_time'] = Variable<String>(serverTime);
    }
    return map;
  }

  TasksCompanion toCompanion(bool nullToAbsent) {
    return TasksCompanion(
      id: Value(id),
      userId: Value(userId),
      enterpriseId: Value(enterpriseId),
      enterprise: Value(enterprise),
      unitId: unitId == null && nullToAbsent
          ? const Value.absent()
          : Value(unitId),
      unit: Value(unit),
      plan: Value(plan),
      name: Value(name),
      kind: Value(kind),
      dueOn: dueOn == null && nullToAbsent
          ? const Value.absent()
          : Value(dueOn),
      pointCount: Value(pointCount),
      doneCount: Value(doneCount),
      onServer: Value(onServer),
      extraJson: extraJson == null && nullToAbsent
          ? const Value.absent()
          : Value(extraJson),
      downloadedAt: downloadedAt == null && nullToAbsent
          ? const Value.absent()
          : Value(downloadedAt),
      serverTime: serverTime == null && nullToAbsent
          ? const Value.absent()
          : Value(serverTime),
    );
  }

  factory TaskRow.fromJson(
    Map<String, dynamic> json, {
    ValueSerializer? serializer,
  }) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return TaskRow(
      id: serializer.fromJson<String>(json['id']),
      userId: serializer.fromJson<String>(json['userId']),
      enterpriseId: serializer.fromJson<String>(json['enterpriseId']),
      enterprise: serializer.fromJson<String>(json['enterprise']),
      unitId: serializer.fromJson<String?>(json['unitId']),
      unit: serializer.fromJson<String>(json['unit']),
      plan: serializer.fromJson<String>(json['plan']),
      name: serializer.fromJson<String>(json['name']),
      kind: serializer.fromJson<String>(json['kind']),
      dueOn: serializer.fromJson<String?>(json['dueOn']),
      pointCount: serializer.fromJson<int>(json['pointCount']),
      doneCount: serializer.fromJson<int>(json['doneCount']),
      onServer: serializer.fromJson<bool>(json['onServer']),
      extraJson: serializer.fromJson<String?>(json['extraJson']),
      downloadedAt: serializer.fromJson<DateTime?>(json['downloadedAt']),
      serverTime: serializer.fromJson<String?>(json['serverTime']),
    );
  }
  @override
  Map<String, dynamic> toJson({ValueSerializer? serializer}) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return <String, dynamic>{
      'id': serializer.toJson<String>(id),
      'userId': serializer.toJson<String>(userId),
      'enterpriseId': serializer.toJson<String>(enterpriseId),
      'enterprise': serializer.toJson<String>(enterprise),
      'unitId': serializer.toJson<String?>(unitId),
      'unit': serializer.toJson<String>(unit),
      'plan': serializer.toJson<String>(plan),
      'name': serializer.toJson<String>(name),
      'kind': serializer.toJson<String>(kind),
      'dueOn': serializer.toJson<String?>(dueOn),
      'pointCount': serializer.toJson<int>(pointCount),
      'doneCount': serializer.toJson<int>(doneCount),
      'onServer': serializer.toJson<bool>(onServer),
      'extraJson': serializer.toJson<String?>(extraJson),
      'downloadedAt': serializer.toJson<DateTime?>(downloadedAt),
      'serverTime': serializer.toJson<String?>(serverTime),
    };
  }

  TaskRow copyWith({
    String? id,
    String? userId,
    String? enterpriseId,
    String? enterprise,
    Value<String?> unitId = const Value.absent(),
    String? unit,
    String? plan,
    String? name,
    String? kind,
    Value<String?> dueOn = const Value.absent(),
    int? pointCount,
    int? doneCount,
    bool? onServer,
    Value<String?> extraJson = const Value.absent(),
    Value<DateTime?> downloadedAt = const Value.absent(),
    Value<String?> serverTime = const Value.absent(),
  }) => TaskRow(
    id: id ?? this.id,
    userId: userId ?? this.userId,
    enterpriseId: enterpriseId ?? this.enterpriseId,
    enterprise: enterprise ?? this.enterprise,
    unitId: unitId.present ? unitId.value : this.unitId,
    unit: unit ?? this.unit,
    plan: plan ?? this.plan,
    name: name ?? this.name,
    kind: kind ?? this.kind,
    dueOn: dueOn.present ? dueOn.value : this.dueOn,
    pointCount: pointCount ?? this.pointCount,
    doneCount: doneCount ?? this.doneCount,
    onServer: onServer ?? this.onServer,
    extraJson: extraJson.present ? extraJson.value : this.extraJson,
    downloadedAt: downloadedAt.present ? downloadedAt.value : this.downloadedAt,
    serverTime: serverTime.present ? serverTime.value : this.serverTime,
  );
  TaskRow copyWithCompanion(TasksCompanion data) {
    return TaskRow(
      id: data.id.present ? data.id.value : this.id,
      userId: data.userId.present ? data.userId.value : this.userId,
      enterpriseId: data.enterpriseId.present
          ? data.enterpriseId.value
          : this.enterpriseId,
      enterprise: data.enterprise.present
          ? data.enterprise.value
          : this.enterprise,
      unitId: data.unitId.present ? data.unitId.value : this.unitId,
      unit: data.unit.present ? data.unit.value : this.unit,
      plan: data.plan.present ? data.plan.value : this.plan,
      name: data.name.present ? data.name.value : this.name,
      kind: data.kind.present ? data.kind.value : this.kind,
      dueOn: data.dueOn.present ? data.dueOn.value : this.dueOn,
      pointCount: data.pointCount.present
          ? data.pointCount.value
          : this.pointCount,
      doneCount: data.doneCount.present ? data.doneCount.value : this.doneCount,
      onServer: data.onServer.present ? data.onServer.value : this.onServer,
      extraJson: data.extraJson.present ? data.extraJson.value : this.extraJson,
      downloadedAt: data.downloadedAt.present
          ? data.downloadedAt.value
          : this.downloadedAt,
      serverTime: data.serverTime.present
          ? data.serverTime.value
          : this.serverTime,
    );
  }

  @override
  String toString() {
    return (StringBuffer('TaskRow(')
          ..write('id: $id, ')
          ..write('userId: $userId, ')
          ..write('enterpriseId: $enterpriseId, ')
          ..write('enterprise: $enterprise, ')
          ..write('unitId: $unitId, ')
          ..write('unit: $unit, ')
          ..write('plan: $plan, ')
          ..write('name: $name, ')
          ..write('kind: $kind, ')
          ..write('dueOn: $dueOn, ')
          ..write('pointCount: $pointCount, ')
          ..write('doneCount: $doneCount, ')
          ..write('onServer: $onServer, ')
          ..write('extraJson: $extraJson, ')
          ..write('downloadedAt: $downloadedAt, ')
          ..write('serverTime: $serverTime')
          ..write(')'))
        .toString();
  }

  @override
  int get hashCode => Object.hash(
    id,
    userId,
    enterpriseId,
    enterprise,
    unitId,
    unit,
    plan,
    name,
    kind,
    dueOn,
    pointCount,
    doneCount,
    onServer,
    extraJson,
    downloadedAt,
    serverTime,
  );
  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      (other is TaskRow &&
          other.id == this.id &&
          other.userId == this.userId &&
          other.enterpriseId == this.enterpriseId &&
          other.enterprise == this.enterprise &&
          other.unitId == this.unitId &&
          other.unit == this.unit &&
          other.plan == this.plan &&
          other.name == this.name &&
          other.kind == this.kind &&
          other.dueOn == this.dueOn &&
          other.pointCount == this.pointCount &&
          other.doneCount == this.doneCount &&
          other.onServer == this.onServer &&
          other.extraJson == this.extraJson &&
          other.downloadedAt == this.downloadedAt &&
          other.serverTime == this.serverTime);
}

class TasksCompanion extends UpdateCompanion<TaskRow> {
  final Value<String> id;
  final Value<String> userId;
  final Value<String> enterpriseId;
  final Value<String> enterprise;
  final Value<String?> unitId;
  final Value<String> unit;
  final Value<String> plan;
  final Value<String> name;
  final Value<String> kind;
  final Value<String?> dueOn;
  final Value<int> pointCount;
  final Value<int> doneCount;
  final Value<bool> onServer;
  final Value<String?> extraJson;
  final Value<DateTime?> downloadedAt;
  final Value<String?> serverTime;
  final Value<int> rowid;
  const TasksCompanion({
    this.id = const Value.absent(),
    this.userId = const Value.absent(),
    this.enterpriseId = const Value.absent(),
    this.enterprise = const Value.absent(),
    this.unitId = const Value.absent(),
    this.unit = const Value.absent(),
    this.plan = const Value.absent(),
    this.name = const Value.absent(),
    this.kind = const Value.absent(),
    this.dueOn = const Value.absent(),
    this.pointCount = const Value.absent(),
    this.doneCount = const Value.absent(),
    this.onServer = const Value.absent(),
    this.extraJson = const Value.absent(),
    this.downloadedAt = const Value.absent(),
    this.serverTime = const Value.absent(),
    this.rowid = const Value.absent(),
  });
  TasksCompanion.insert({
    required String id,
    required String userId,
    this.enterpriseId = const Value.absent(),
    this.enterprise = const Value.absent(),
    this.unitId = const Value.absent(),
    this.unit = const Value.absent(),
    this.plan = const Value.absent(),
    required String name,
    this.kind = const Value.absent(),
    this.dueOn = const Value.absent(),
    this.pointCount = const Value.absent(),
    this.doneCount = const Value.absent(),
    this.onServer = const Value.absent(),
    this.extraJson = const Value.absent(),
    this.downloadedAt = const Value.absent(),
    this.serverTime = const Value.absent(),
    this.rowid = const Value.absent(),
  }) : id = Value(id),
       userId = Value(userId),
       name = Value(name);
  static Insertable<TaskRow> custom({
    Expression<String>? id,
    Expression<String>? userId,
    Expression<String>? enterpriseId,
    Expression<String>? enterprise,
    Expression<String>? unitId,
    Expression<String>? unit,
    Expression<String>? plan,
    Expression<String>? name,
    Expression<String>? kind,
    Expression<String>? dueOn,
    Expression<int>? pointCount,
    Expression<int>? doneCount,
    Expression<bool>? onServer,
    Expression<String>? extraJson,
    Expression<DateTime>? downloadedAt,
    Expression<String>? serverTime,
    Expression<int>? rowid,
  }) {
    return RawValuesInsertable({
      if (id != null) 'id': id,
      if (userId != null) 'user_id': userId,
      if (enterpriseId != null) 'enterprise_id': enterpriseId,
      if (enterprise != null) 'enterprise': enterprise,
      if (unitId != null) 'unit_id': unitId,
      if (unit != null) 'unit': unit,
      if (plan != null) 'plan': plan,
      if (name != null) 'name': name,
      if (kind != null) 'kind': kind,
      if (dueOn != null) 'due_on': dueOn,
      if (pointCount != null) 'point_count': pointCount,
      if (doneCount != null) 'done_count': doneCount,
      if (onServer != null) 'on_server': onServer,
      if (extraJson != null) 'extra_json': extraJson,
      if (downloadedAt != null) 'downloaded_at': downloadedAt,
      if (serverTime != null) 'server_time': serverTime,
      if (rowid != null) 'rowid': rowid,
    });
  }

  TasksCompanion copyWith({
    Value<String>? id,
    Value<String>? userId,
    Value<String>? enterpriseId,
    Value<String>? enterprise,
    Value<String?>? unitId,
    Value<String>? unit,
    Value<String>? plan,
    Value<String>? name,
    Value<String>? kind,
    Value<String?>? dueOn,
    Value<int>? pointCount,
    Value<int>? doneCount,
    Value<bool>? onServer,
    Value<String?>? extraJson,
    Value<DateTime?>? downloadedAt,
    Value<String?>? serverTime,
    Value<int>? rowid,
  }) {
    return TasksCompanion(
      id: id ?? this.id,
      userId: userId ?? this.userId,
      enterpriseId: enterpriseId ?? this.enterpriseId,
      enterprise: enterprise ?? this.enterprise,
      unitId: unitId ?? this.unitId,
      unit: unit ?? this.unit,
      plan: plan ?? this.plan,
      name: name ?? this.name,
      kind: kind ?? this.kind,
      dueOn: dueOn ?? this.dueOn,
      pointCount: pointCount ?? this.pointCount,
      doneCount: doneCount ?? this.doneCount,
      onServer: onServer ?? this.onServer,
      extraJson: extraJson ?? this.extraJson,
      downloadedAt: downloadedAt ?? this.downloadedAt,
      serverTime: serverTime ?? this.serverTime,
      rowid: rowid ?? this.rowid,
    );
  }

  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    if (id.present) {
      map['id'] = Variable<String>(id.value);
    }
    if (userId.present) {
      map['user_id'] = Variable<String>(userId.value);
    }
    if (enterpriseId.present) {
      map['enterprise_id'] = Variable<String>(enterpriseId.value);
    }
    if (enterprise.present) {
      map['enterprise'] = Variable<String>(enterprise.value);
    }
    if (unitId.present) {
      map['unit_id'] = Variable<String>(unitId.value);
    }
    if (unit.present) {
      map['unit'] = Variable<String>(unit.value);
    }
    if (plan.present) {
      map['plan'] = Variable<String>(plan.value);
    }
    if (name.present) {
      map['name'] = Variable<String>(name.value);
    }
    if (kind.present) {
      map['kind'] = Variable<String>(kind.value);
    }
    if (dueOn.present) {
      map['due_on'] = Variable<String>(dueOn.value);
    }
    if (pointCount.present) {
      map['point_count'] = Variable<int>(pointCount.value);
    }
    if (doneCount.present) {
      map['done_count'] = Variable<int>(doneCount.value);
    }
    if (onServer.present) {
      map['on_server'] = Variable<bool>(onServer.value);
    }
    if (extraJson.present) {
      map['extra_json'] = Variable<String>(extraJson.value);
    }
    if (downloadedAt.present) {
      map['downloaded_at'] = Variable<DateTime>(downloadedAt.value);
    }
    if (serverTime.present) {
      map['server_time'] = Variable<String>(serverTime.value);
    }
    if (rowid.present) {
      map['rowid'] = Variable<int>(rowid.value);
    }
    return map;
  }

  @override
  String toString() {
    return (StringBuffer('TasksCompanion(')
          ..write('id: $id, ')
          ..write('userId: $userId, ')
          ..write('enterpriseId: $enterpriseId, ')
          ..write('enterprise: $enterprise, ')
          ..write('unitId: $unitId, ')
          ..write('unit: $unit, ')
          ..write('plan: $plan, ')
          ..write('name: $name, ')
          ..write('kind: $kind, ')
          ..write('dueOn: $dueOn, ')
          ..write('pointCount: $pointCount, ')
          ..write('doneCount: $doneCount, ')
          ..write('onServer: $onServer, ')
          ..write('extraJson: $extraJson, ')
          ..write('downloadedAt: $downloadedAt, ')
          ..write('serverTime: $serverTime, ')
          ..write('rowid: $rowid')
          ..write(')'))
        .toString();
  }
}

class $TaskPointsTable extends TaskPoints
    with TableInfo<$TaskPointsTable, PointRow> {
  @override
  final GeneratedDatabase attachedDatabase;
  final String? _alias;
  $TaskPointsTable(this.attachedDatabase, [this._alias]);
  static const VerificationMeta _taskIdMeta = const VerificationMeta('taskId');
  @override
  late final GeneratedColumn<String> taskId = GeneratedColumn<String>(
    'task_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _pointIdMeta = const VerificationMeta(
    'pointId',
  );
  @override
  late final GeneratedColumn<String> pointId = GeneratedColumn<String>(
    'point_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _seqMeta = const VerificationMeta('seq');
  @override
  late final GeneratedColumn<int> seq = GeneratedColumn<int>(
    'seq',
    aliasedName,
    false,
    type: DriftSqlType.int,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _codeMeta = const VerificationMeta('code');
  @override
  late final GeneratedColumn<String> code = GeneratedColumn<String>(
    'code',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _componentMeta = const VerificationMeta(
    'component',
  );
  @override
  late final GeneratedColumn<String> component = GeneratedColumn<String>(
    'component',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _mediumMeta = const VerificationMeta('medium');
  @override
  late final GeneratedColumn<String> medium = GeneratedColumn<String>(
    'medium',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _accessibleMeta = const VerificationMeta(
    'accessible',
  );
  @override
  late final GeneratedColumn<bool> accessible = GeneratedColumn<bool>(
    'accessible',
    aliasedName,
    false,
    type: DriftSqlType.bool,
    requiredDuringInsert: false,
    defaultConstraints: GeneratedColumn.constraintIsAlways(
      'CHECK ("accessible" IN (0, 1))',
    ),
    defaultValue: const Constant(true),
  );
  static const VerificationMeta _doneMeta = const VerificationMeta('done');
  @override
  late final GeneratedColumn<bool> done = GeneratedColumn<bool>(
    'done',
    aliasedName,
    false,
    type: DriftSqlType.bool,
    requiredDuringInsert: false,
    defaultConstraints: GeneratedColumn.constraintIsAlways(
      'CHECK ("done" IN (0, 1))',
    ),
    defaultValue: const Constant(false),
  );
  static const VerificationMeta _groupIdMeta = const VerificationMeta(
    'groupId',
  );
  @override
  late final GeneratedColumn<String> groupId = GeneratedColumn<String>(
    'group_id',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _groupCodeMeta = const VerificationMeta(
    'groupCode',
  );
  @override
  late final GeneratedColumn<String> groupCode = GeneratedColumn<String>(
    'group_code',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _tagNoMeta = const VerificationMeta('tagNo');
  @override
  late final GeneratedColumn<String> tagNo = GeneratedColumn<String>(
    'tag_no',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _sizeMmMeta = const VerificationMeta('sizeMm');
  @override
  late final GeneratedColumn<double> sizeMm = GeneratedColumn<double>(
    'size_mm',
    aliasedName,
    true,
    type: DriftSqlType.double,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _materialMeta = const VerificationMeta(
    'material',
  );
  @override
  late final GeneratedColumn<String> material = GeneratedColumn<String>(
    'material',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _photoIdMeta = const VerificationMeta(
    'photoId',
  );
  @override
  late final GeneratedColumn<String> photoId = GeneratedColumn<String>(
    'photo_id',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _xMeta = const VerificationMeta('x');
  @override
  late final GeneratedColumn<double> x = GeneratedColumn<double>(
    'x',
    aliasedName,
    true,
    type: DriftSqlType.double,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _yMeta = const VerificationMeta('y');
  @override
  late final GeneratedColumn<double> y = GeneratedColumn<double>(
    'y',
    aliasedName,
    true,
    type: DriftSqlType.double,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _thresholdMeta = const VerificationMeta(
    'threshold',
  );
  @override
  late final GeneratedColumn<double> threshold = GeneratedColumn<double>(
    'threshold',
    aliasedName,
    true,
    type: DriftSqlType.double,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _thresholdRefMeta = const VerificationMeta(
    'thresholdRef',
  );
  @override
  late final GeneratedColumn<String> thresholdRef = GeneratedColumn<String>(
    'threshold_ref',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _lastJsonMeta = const VerificationMeta(
    'lastJson',
  );
  @override
  late final GeneratedColumn<String> lastJson = GeneratedColumn<String>(
    'last_json',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  @override
  List<GeneratedColumn> get $columns => [
    taskId,
    pointId,
    seq,
    code,
    component,
    medium,
    accessible,
    done,
    groupId,
    groupCode,
    tagNo,
    sizeMm,
    material,
    photoId,
    x,
    y,
    threshold,
    thresholdRef,
    lastJson,
  ];
  @override
  String get aliasedName => _alias ?? actualTableName;
  @override
  String get actualTableName => $name;
  static const String $name = 'task_points';
  @override
  VerificationContext validateIntegrity(
    Insertable<PointRow> instance, {
    bool isInserting = false,
  }) {
    final context = VerificationContext();
    final data = instance.toColumns(true);
    if (data.containsKey('task_id')) {
      context.handle(
        _taskIdMeta,
        taskId.isAcceptableOrUnknown(data['task_id']!, _taskIdMeta),
      );
    } else if (isInserting) {
      context.missing(_taskIdMeta);
    }
    if (data.containsKey('point_id')) {
      context.handle(
        _pointIdMeta,
        pointId.isAcceptableOrUnknown(data['point_id']!, _pointIdMeta),
      );
    } else if (isInserting) {
      context.missing(_pointIdMeta);
    }
    if (data.containsKey('seq')) {
      context.handle(
        _seqMeta,
        seq.isAcceptableOrUnknown(data['seq']!, _seqMeta),
      );
    } else if (isInserting) {
      context.missing(_seqMeta);
    }
    if (data.containsKey('code')) {
      context.handle(
        _codeMeta,
        code.isAcceptableOrUnknown(data['code']!, _codeMeta),
      );
    } else if (isInserting) {
      context.missing(_codeMeta);
    }
    if (data.containsKey('component')) {
      context.handle(
        _componentMeta,
        component.isAcceptableOrUnknown(data['component']!, _componentMeta),
      );
    }
    if (data.containsKey('medium')) {
      context.handle(
        _mediumMeta,
        medium.isAcceptableOrUnknown(data['medium']!, _mediumMeta),
      );
    }
    if (data.containsKey('accessible')) {
      context.handle(
        _accessibleMeta,
        accessible.isAcceptableOrUnknown(data['accessible']!, _accessibleMeta),
      );
    }
    if (data.containsKey('done')) {
      context.handle(
        _doneMeta,
        done.isAcceptableOrUnknown(data['done']!, _doneMeta),
      );
    }
    if (data.containsKey('group_id')) {
      context.handle(
        _groupIdMeta,
        groupId.isAcceptableOrUnknown(data['group_id']!, _groupIdMeta),
      );
    }
    if (data.containsKey('group_code')) {
      context.handle(
        _groupCodeMeta,
        groupCode.isAcceptableOrUnknown(data['group_code']!, _groupCodeMeta),
      );
    }
    if (data.containsKey('tag_no')) {
      context.handle(
        _tagNoMeta,
        tagNo.isAcceptableOrUnknown(data['tag_no']!, _tagNoMeta),
      );
    }
    if (data.containsKey('size_mm')) {
      context.handle(
        _sizeMmMeta,
        sizeMm.isAcceptableOrUnknown(data['size_mm']!, _sizeMmMeta),
      );
    }
    if (data.containsKey('material')) {
      context.handle(
        _materialMeta,
        material.isAcceptableOrUnknown(data['material']!, _materialMeta),
      );
    }
    if (data.containsKey('photo_id')) {
      context.handle(
        _photoIdMeta,
        photoId.isAcceptableOrUnknown(data['photo_id']!, _photoIdMeta),
      );
    }
    if (data.containsKey('x')) {
      context.handle(_xMeta, x.isAcceptableOrUnknown(data['x']!, _xMeta));
    }
    if (data.containsKey('y')) {
      context.handle(_yMeta, y.isAcceptableOrUnknown(data['y']!, _yMeta));
    }
    if (data.containsKey('threshold')) {
      context.handle(
        _thresholdMeta,
        threshold.isAcceptableOrUnknown(data['threshold']!, _thresholdMeta),
      );
    }
    if (data.containsKey('threshold_ref')) {
      context.handle(
        _thresholdRefMeta,
        thresholdRef.isAcceptableOrUnknown(
          data['threshold_ref']!,
          _thresholdRefMeta,
        ),
      );
    }
    if (data.containsKey('last_json')) {
      context.handle(
        _lastJsonMeta,
        lastJson.isAcceptableOrUnknown(data['last_json']!, _lastJsonMeta),
      );
    }
    return context;
  }

  @override
  Set<GeneratedColumn> get $primaryKey => {taskId, pointId};
  @override
  PointRow map(Map<String, dynamic> data, {String? tablePrefix}) {
    final effectivePrefix = tablePrefix != null ? '$tablePrefix.' : '';
    return PointRow(
      taskId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}task_id'],
      )!,
      pointId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}point_id'],
      )!,
      seq: attachedDatabase.typeMapping.read(
        DriftSqlType.int,
        data['${effectivePrefix}seq'],
      )!,
      code: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}code'],
      )!,
      component: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}component'],
      )!,
      medium: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}medium'],
      )!,
      accessible: attachedDatabase.typeMapping.read(
        DriftSqlType.bool,
        data['${effectivePrefix}accessible'],
      )!,
      done: attachedDatabase.typeMapping.read(
        DriftSqlType.bool,
        data['${effectivePrefix}done'],
      )!,
      groupId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}group_id'],
      ),
      groupCode: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}group_code'],
      ),
      tagNo: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}tag_no'],
      ),
      sizeMm: attachedDatabase.typeMapping.read(
        DriftSqlType.double,
        data['${effectivePrefix}size_mm'],
      ),
      material: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}material'],
      ),
      photoId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}photo_id'],
      ),
      x: attachedDatabase.typeMapping.read(
        DriftSqlType.double,
        data['${effectivePrefix}x'],
      ),
      y: attachedDatabase.typeMapping.read(
        DriftSqlType.double,
        data['${effectivePrefix}y'],
      ),
      threshold: attachedDatabase.typeMapping.read(
        DriftSqlType.double,
        data['${effectivePrefix}threshold'],
      ),
      thresholdRef: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}threshold_ref'],
      ),
      lastJson: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}last_json'],
      ),
    );
  }

  @override
  $TaskPointsTable createAlias(String alias) {
    return $TaskPointsTable(attachedDatabase, alias);
  }
}

class PointRow extends DataClass implements Insertable<PointRow> {
  final String taskId;
  final String pointId;
  final int seq;
  final String code;
  final String component;
  final String medium;
  final bool accessible;
  final bool done;
  final String? groupId;
  final String? groupCode;
  final String? tagNo;
  final double? sizeMm;
  final String? material;
  final String? photoId;
  final double? x;
  final double? y;
  final double? threshold;
  final String? thresholdRef;
  final String? lastJson;
  const PointRow({
    required this.taskId,
    required this.pointId,
    required this.seq,
    required this.code,
    required this.component,
    required this.medium,
    required this.accessible,
    required this.done,
    this.groupId,
    this.groupCode,
    this.tagNo,
    this.sizeMm,
    this.material,
    this.photoId,
    this.x,
    this.y,
    this.threshold,
    this.thresholdRef,
    this.lastJson,
  });
  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    map['task_id'] = Variable<String>(taskId);
    map['point_id'] = Variable<String>(pointId);
    map['seq'] = Variable<int>(seq);
    map['code'] = Variable<String>(code);
    map['component'] = Variable<String>(component);
    map['medium'] = Variable<String>(medium);
    map['accessible'] = Variable<bool>(accessible);
    map['done'] = Variable<bool>(done);
    if (!nullToAbsent || groupId != null) {
      map['group_id'] = Variable<String>(groupId);
    }
    if (!nullToAbsent || groupCode != null) {
      map['group_code'] = Variable<String>(groupCode);
    }
    if (!nullToAbsent || tagNo != null) {
      map['tag_no'] = Variable<String>(tagNo);
    }
    if (!nullToAbsent || sizeMm != null) {
      map['size_mm'] = Variable<double>(sizeMm);
    }
    if (!nullToAbsent || material != null) {
      map['material'] = Variable<String>(material);
    }
    if (!nullToAbsent || photoId != null) {
      map['photo_id'] = Variable<String>(photoId);
    }
    if (!nullToAbsent || x != null) {
      map['x'] = Variable<double>(x);
    }
    if (!nullToAbsent || y != null) {
      map['y'] = Variable<double>(y);
    }
    if (!nullToAbsent || threshold != null) {
      map['threshold'] = Variable<double>(threshold);
    }
    if (!nullToAbsent || thresholdRef != null) {
      map['threshold_ref'] = Variable<String>(thresholdRef);
    }
    if (!nullToAbsent || lastJson != null) {
      map['last_json'] = Variable<String>(lastJson);
    }
    return map;
  }

  TaskPointsCompanion toCompanion(bool nullToAbsent) {
    return TaskPointsCompanion(
      taskId: Value(taskId),
      pointId: Value(pointId),
      seq: Value(seq),
      code: Value(code),
      component: Value(component),
      medium: Value(medium),
      accessible: Value(accessible),
      done: Value(done),
      groupId: groupId == null && nullToAbsent
          ? const Value.absent()
          : Value(groupId),
      groupCode: groupCode == null && nullToAbsent
          ? const Value.absent()
          : Value(groupCode),
      tagNo: tagNo == null && nullToAbsent
          ? const Value.absent()
          : Value(tagNo),
      sizeMm: sizeMm == null && nullToAbsent
          ? const Value.absent()
          : Value(sizeMm),
      material: material == null && nullToAbsent
          ? const Value.absent()
          : Value(material),
      photoId: photoId == null && nullToAbsent
          ? const Value.absent()
          : Value(photoId),
      x: x == null && nullToAbsent ? const Value.absent() : Value(x),
      y: y == null && nullToAbsent ? const Value.absent() : Value(y),
      threshold: threshold == null && nullToAbsent
          ? const Value.absent()
          : Value(threshold),
      thresholdRef: thresholdRef == null && nullToAbsent
          ? const Value.absent()
          : Value(thresholdRef),
      lastJson: lastJson == null && nullToAbsent
          ? const Value.absent()
          : Value(lastJson),
    );
  }

  factory PointRow.fromJson(
    Map<String, dynamic> json, {
    ValueSerializer? serializer,
  }) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return PointRow(
      taskId: serializer.fromJson<String>(json['taskId']),
      pointId: serializer.fromJson<String>(json['pointId']),
      seq: serializer.fromJson<int>(json['seq']),
      code: serializer.fromJson<String>(json['code']),
      component: serializer.fromJson<String>(json['component']),
      medium: serializer.fromJson<String>(json['medium']),
      accessible: serializer.fromJson<bool>(json['accessible']),
      done: serializer.fromJson<bool>(json['done']),
      groupId: serializer.fromJson<String?>(json['groupId']),
      groupCode: serializer.fromJson<String?>(json['groupCode']),
      tagNo: serializer.fromJson<String?>(json['tagNo']),
      sizeMm: serializer.fromJson<double?>(json['sizeMm']),
      material: serializer.fromJson<String?>(json['material']),
      photoId: serializer.fromJson<String?>(json['photoId']),
      x: serializer.fromJson<double?>(json['x']),
      y: serializer.fromJson<double?>(json['y']),
      threshold: serializer.fromJson<double?>(json['threshold']),
      thresholdRef: serializer.fromJson<String?>(json['thresholdRef']),
      lastJson: serializer.fromJson<String?>(json['lastJson']),
    );
  }
  @override
  Map<String, dynamic> toJson({ValueSerializer? serializer}) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return <String, dynamic>{
      'taskId': serializer.toJson<String>(taskId),
      'pointId': serializer.toJson<String>(pointId),
      'seq': serializer.toJson<int>(seq),
      'code': serializer.toJson<String>(code),
      'component': serializer.toJson<String>(component),
      'medium': serializer.toJson<String>(medium),
      'accessible': serializer.toJson<bool>(accessible),
      'done': serializer.toJson<bool>(done),
      'groupId': serializer.toJson<String?>(groupId),
      'groupCode': serializer.toJson<String?>(groupCode),
      'tagNo': serializer.toJson<String?>(tagNo),
      'sizeMm': serializer.toJson<double?>(sizeMm),
      'material': serializer.toJson<String?>(material),
      'photoId': serializer.toJson<String?>(photoId),
      'x': serializer.toJson<double?>(x),
      'y': serializer.toJson<double?>(y),
      'threshold': serializer.toJson<double?>(threshold),
      'thresholdRef': serializer.toJson<String?>(thresholdRef),
      'lastJson': serializer.toJson<String?>(lastJson),
    };
  }

  PointRow copyWith({
    String? taskId,
    String? pointId,
    int? seq,
    String? code,
    String? component,
    String? medium,
    bool? accessible,
    bool? done,
    Value<String?> groupId = const Value.absent(),
    Value<String?> groupCode = const Value.absent(),
    Value<String?> tagNo = const Value.absent(),
    Value<double?> sizeMm = const Value.absent(),
    Value<String?> material = const Value.absent(),
    Value<String?> photoId = const Value.absent(),
    Value<double?> x = const Value.absent(),
    Value<double?> y = const Value.absent(),
    Value<double?> threshold = const Value.absent(),
    Value<String?> thresholdRef = const Value.absent(),
    Value<String?> lastJson = const Value.absent(),
  }) => PointRow(
    taskId: taskId ?? this.taskId,
    pointId: pointId ?? this.pointId,
    seq: seq ?? this.seq,
    code: code ?? this.code,
    component: component ?? this.component,
    medium: medium ?? this.medium,
    accessible: accessible ?? this.accessible,
    done: done ?? this.done,
    groupId: groupId.present ? groupId.value : this.groupId,
    groupCode: groupCode.present ? groupCode.value : this.groupCode,
    tagNo: tagNo.present ? tagNo.value : this.tagNo,
    sizeMm: sizeMm.present ? sizeMm.value : this.sizeMm,
    material: material.present ? material.value : this.material,
    photoId: photoId.present ? photoId.value : this.photoId,
    x: x.present ? x.value : this.x,
    y: y.present ? y.value : this.y,
    threshold: threshold.present ? threshold.value : this.threshold,
    thresholdRef: thresholdRef.present ? thresholdRef.value : this.thresholdRef,
    lastJson: lastJson.present ? lastJson.value : this.lastJson,
  );
  PointRow copyWithCompanion(TaskPointsCompanion data) {
    return PointRow(
      taskId: data.taskId.present ? data.taskId.value : this.taskId,
      pointId: data.pointId.present ? data.pointId.value : this.pointId,
      seq: data.seq.present ? data.seq.value : this.seq,
      code: data.code.present ? data.code.value : this.code,
      component: data.component.present ? data.component.value : this.component,
      medium: data.medium.present ? data.medium.value : this.medium,
      accessible: data.accessible.present
          ? data.accessible.value
          : this.accessible,
      done: data.done.present ? data.done.value : this.done,
      groupId: data.groupId.present ? data.groupId.value : this.groupId,
      groupCode: data.groupCode.present ? data.groupCode.value : this.groupCode,
      tagNo: data.tagNo.present ? data.tagNo.value : this.tagNo,
      sizeMm: data.sizeMm.present ? data.sizeMm.value : this.sizeMm,
      material: data.material.present ? data.material.value : this.material,
      photoId: data.photoId.present ? data.photoId.value : this.photoId,
      x: data.x.present ? data.x.value : this.x,
      y: data.y.present ? data.y.value : this.y,
      threshold: data.threshold.present ? data.threshold.value : this.threshold,
      thresholdRef: data.thresholdRef.present
          ? data.thresholdRef.value
          : this.thresholdRef,
      lastJson: data.lastJson.present ? data.lastJson.value : this.lastJson,
    );
  }

  @override
  String toString() {
    return (StringBuffer('PointRow(')
          ..write('taskId: $taskId, ')
          ..write('pointId: $pointId, ')
          ..write('seq: $seq, ')
          ..write('code: $code, ')
          ..write('component: $component, ')
          ..write('medium: $medium, ')
          ..write('accessible: $accessible, ')
          ..write('done: $done, ')
          ..write('groupId: $groupId, ')
          ..write('groupCode: $groupCode, ')
          ..write('tagNo: $tagNo, ')
          ..write('sizeMm: $sizeMm, ')
          ..write('material: $material, ')
          ..write('photoId: $photoId, ')
          ..write('x: $x, ')
          ..write('y: $y, ')
          ..write('threshold: $threshold, ')
          ..write('thresholdRef: $thresholdRef, ')
          ..write('lastJson: $lastJson')
          ..write(')'))
        .toString();
  }

  @override
  int get hashCode => Object.hash(
    taskId,
    pointId,
    seq,
    code,
    component,
    medium,
    accessible,
    done,
    groupId,
    groupCode,
    tagNo,
    sizeMm,
    material,
    photoId,
    x,
    y,
    threshold,
    thresholdRef,
    lastJson,
  );
  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      (other is PointRow &&
          other.taskId == this.taskId &&
          other.pointId == this.pointId &&
          other.seq == this.seq &&
          other.code == this.code &&
          other.component == this.component &&
          other.medium == this.medium &&
          other.accessible == this.accessible &&
          other.done == this.done &&
          other.groupId == this.groupId &&
          other.groupCode == this.groupCode &&
          other.tagNo == this.tagNo &&
          other.sizeMm == this.sizeMm &&
          other.material == this.material &&
          other.photoId == this.photoId &&
          other.x == this.x &&
          other.y == this.y &&
          other.threshold == this.threshold &&
          other.thresholdRef == this.thresholdRef &&
          other.lastJson == this.lastJson);
}

class TaskPointsCompanion extends UpdateCompanion<PointRow> {
  final Value<String> taskId;
  final Value<String> pointId;
  final Value<int> seq;
  final Value<String> code;
  final Value<String> component;
  final Value<String> medium;
  final Value<bool> accessible;
  final Value<bool> done;
  final Value<String?> groupId;
  final Value<String?> groupCode;
  final Value<String?> tagNo;
  final Value<double?> sizeMm;
  final Value<String?> material;
  final Value<String?> photoId;
  final Value<double?> x;
  final Value<double?> y;
  final Value<double?> threshold;
  final Value<String?> thresholdRef;
  final Value<String?> lastJson;
  final Value<int> rowid;
  const TaskPointsCompanion({
    this.taskId = const Value.absent(),
    this.pointId = const Value.absent(),
    this.seq = const Value.absent(),
    this.code = const Value.absent(),
    this.component = const Value.absent(),
    this.medium = const Value.absent(),
    this.accessible = const Value.absent(),
    this.done = const Value.absent(),
    this.groupId = const Value.absent(),
    this.groupCode = const Value.absent(),
    this.tagNo = const Value.absent(),
    this.sizeMm = const Value.absent(),
    this.material = const Value.absent(),
    this.photoId = const Value.absent(),
    this.x = const Value.absent(),
    this.y = const Value.absent(),
    this.threshold = const Value.absent(),
    this.thresholdRef = const Value.absent(),
    this.lastJson = const Value.absent(),
    this.rowid = const Value.absent(),
  });
  TaskPointsCompanion.insert({
    required String taskId,
    required String pointId,
    required int seq,
    required String code,
    this.component = const Value.absent(),
    this.medium = const Value.absent(),
    this.accessible = const Value.absent(),
    this.done = const Value.absent(),
    this.groupId = const Value.absent(),
    this.groupCode = const Value.absent(),
    this.tagNo = const Value.absent(),
    this.sizeMm = const Value.absent(),
    this.material = const Value.absent(),
    this.photoId = const Value.absent(),
    this.x = const Value.absent(),
    this.y = const Value.absent(),
    this.threshold = const Value.absent(),
    this.thresholdRef = const Value.absent(),
    this.lastJson = const Value.absent(),
    this.rowid = const Value.absent(),
  }) : taskId = Value(taskId),
       pointId = Value(pointId),
       seq = Value(seq),
       code = Value(code);
  static Insertable<PointRow> custom({
    Expression<String>? taskId,
    Expression<String>? pointId,
    Expression<int>? seq,
    Expression<String>? code,
    Expression<String>? component,
    Expression<String>? medium,
    Expression<bool>? accessible,
    Expression<bool>? done,
    Expression<String>? groupId,
    Expression<String>? groupCode,
    Expression<String>? tagNo,
    Expression<double>? sizeMm,
    Expression<String>? material,
    Expression<String>? photoId,
    Expression<double>? x,
    Expression<double>? y,
    Expression<double>? threshold,
    Expression<String>? thresholdRef,
    Expression<String>? lastJson,
    Expression<int>? rowid,
  }) {
    return RawValuesInsertable({
      if (taskId != null) 'task_id': taskId,
      if (pointId != null) 'point_id': pointId,
      if (seq != null) 'seq': seq,
      if (code != null) 'code': code,
      if (component != null) 'component': component,
      if (medium != null) 'medium': medium,
      if (accessible != null) 'accessible': accessible,
      if (done != null) 'done': done,
      if (groupId != null) 'group_id': groupId,
      if (groupCode != null) 'group_code': groupCode,
      if (tagNo != null) 'tag_no': tagNo,
      if (sizeMm != null) 'size_mm': sizeMm,
      if (material != null) 'material': material,
      if (photoId != null) 'photo_id': photoId,
      if (x != null) 'x': x,
      if (y != null) 'y': y,
      if (threshold != null) 'threshold': threshold,
      if (thresholdRef != null) 'threshold_ref': thresholdRef,
      if (lastJson != null) 'last_json': lastJson,
      if (rowid != null) 'rowid': rowid,
    });
  }

  TaskPointsCompanion copyWith({
    Value<String>? taskId,
    Value<String>? pointId,
    Value<int>? seq,
    Value<String>? code,
    Value<String>? component,
    Value<String>? medium,
    Value<bool>? accessible,
    Value<bool>? done,
    Value<String?>? groupId,
    Value<String?>? groupCode,
    Value<String?>? tagNo,
    Value<double?>? sizeMm,
    Value<String?>? material,
    Value<String?>? photoId,
    Value<double?>? x,
    Value<double?>? y,
    Value<double?>? threshold,
    Value<String?>? thresholdRef,
    Value<String?>? lastJson,
    Value<int>? rowid,
  }) {
    return TaskPointsCompanion(
      taskId: taskId ?? this.taskId,
      pointId: pointId ?? this.pointId,
      seq: seq ?? this.seq,
      code: code ?? this.code,
      component: component ?? this.component,
      medium: medium ?? this.medium,
      accessible: accessible ?? this.accessible,
      done: done ?? this.done,
      groupId: groupId ?? this.groupId,
      groupCode: groupCode ?? this.groupCode,
      tagNo: tagNo ?? this.tagNo,
      sizeMm: sizeMm ?? this.sizeMm,
      material: material ?? this.material,
      photoId: photoId ?? this.photoId,
      x: x ?? this.x,
      y: y ?? this.y,
      threshold: threshold ?? this.threshold,
      thresholdRef: thresholdRef ?? this.thresholdRef,
      lastJson: lastJson ?? this.lastJson,
      rowid: rowid ?? this.rowid,
    );
  }

  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    if (taskId.present) {
      map['task_id'] = Variable<String>(taskId.value);
    }
    if (pointId.present) {
      map['point_id'] = Variable<String>(pointId.value);
    }
    if (seq.present) {
      map['seq'] = Variable<int>(seq.value);
    }
    if (code.present) {
      map['code'] = Variable<String>(code.value);
    }
    if (component.present) {
      map['component'] = Variable<String>(component.value);
    }
    if (medium.present) {
      map['medium'] = Variable<String>(medium.value);
    }
    if (accessible.present) {
      map['accessible'] = Variable<bool>(accessible.value);
    }
    if (done.present) {
      map['done'] = Variable<bool>(done.value);
    }
    if (groupId.present) {
      map['group_id'] = Variable<String>(groupId.value);
    }
    if (groupCode.present) {
      map['group_code'] = Variable<String>(groupCode.value);
    }
    if (tagNo.present) {
      map['tag_no'] = Variable<String>(tagNo.value);
    }
    if (sizeMm.present) {
      map['size_mm'] = Variable<double>(sizeMm.value);
    }
    if (material.present) {
      map['material'] = Variable<String>(material.value);
    }
    if (photoId.present) {
      map['photo_id'] = Variable<String>(photoId.value);
    }
    if (x.present) {
      map['x'] = Variable<double>(x.value);
    }
    if (y.present) {
      map['y'] = Variable<double>(y.value);
    }
    if (threshold.present) {
      map['threshold'] = Variable<double>(threshold.value);
    }
    if (thresholdRef.present) {
      map['threshold_ref'] = Variable<String>(thresholdRef.value);
    }
    if (lastJson.present) {
      map['last_json'] = Variable<String>(lastJson.value);
    }
    if (rowid.present) {
      map['rowid'] = Variable<int>(rowid.value);
    }
    return map;
  }

  @override
  String toString() {
    return (StringBuffer('TaskPointsCompanion(')
          ..write('taskId: $taskId, ')
          ..write('pointId: $pointId, ')
          ..write('seq: $seq, ')
          ..write('code: $code, ')
          ..write('component: $component, ')
          ..write('medium: $medium, ')
          ..write('accessible: $accessible, ')
          ..write('done: $done, ')
          ..write('groupId: $groupId, ')
          ..write('groupCode: $groupCode, ')
          ..write('tagNo: $tagNo, ')
          ..write('sizeMm: $sizeMm, ')
          ..write('material: $material, ')
          ..write('photoId: $photoId, ')
          ..write('x: $x, ')
          ..write('y: $y, ')
          ..write('threshold: $threshold, ')
          ..write('thresholdRef: $thresholdRef, ')
          ..write('lastJson: $lastJson, ')
          ..write('rowid: $rowid')
          ..write(')'))
        .toString();
  }
}

class $PointGroupsTable extends PointGroups
    with TableInfo<$PointGroupsTable, GroupRow> {
  @override
  final GeneratedDatabase attachedDatabase;
  final String? _alias;
  $PointGroupsTable(this.attachedDatabase, [this._alias]);
  static const VerificationMeta _idMeta = const VerificationMeta('id');
  @override
  late final GeneratedColumn<String> id = GeneratedColumn<String>(
    'id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _codeMeta = const VerificationMeta('code');
  @override
  late final GeneratedColumn<String> code = GeneratedColumn<String>(
    'code',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _tagNoMeta = const VerificationMeta('tagNo');
  @override
  late final GeneratedColumn<String> tagNo = GeneratedColumn<String>(
    'tag_no',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _locationMeta = const VerificationMeta(
    'location',
  );
  @override
  late final GeneratedColumn<String> location = GeneratedColumn<String>(
    'location',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _photoIdMeta = const VerificationMeta(
    'photoId',
  );
  @override
  late final GeneratedColumn<String> photoId = GeneratedColumn<String>(
    'photo_id',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _photoShaMeta = const VerificationMeta(
    'photoSha',
  );
  @override
  late final GeneratedColumn<String> photoSha = GeneratedColumn<String>(
    'photo_sha',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _photoVersionMeta = const VerificationMeta(
    'photoVersion',
  );
  @override
  late final GeneratedColumn<int> photoVersion = GeneratedColumn<int>(
    'photo_version',
    aliasedName,
    true,
    type: DriftSqlType.int,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _widthMeta = const VerificationMeta('width');
  @override
  late final GeneratedColumn<int> width = GeneratedColumn<int>(
    'width',
    aliasedName,
    true,
    type: DriftSqlType.int,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _heightMeta = const VerificationMeta('height');
  @override
  late final GeneratedColumn<int> height = GeneratedColumn<int>(
    'height',
    aliasedName,
    true,
    type: DriftSqlType.int,
    requiredDuringInsert: false,
  );
  @override
  List<GeneratedColumn> get $columns => [
    id,
    code,
    tagNo,
    location,
    photoId,
    photoSha,
    photoVersion,
    width,
    height,
  ];
  @override
  String get aliasedName => _alias ?? actualTableName;
  @override
  String get actualTableName => $name;
  static const String $name = 'point_groups';
  @override
  VerificationContext validateIntegrity(
    Insertable<GroupRow> instance, {
    bool isInserting = false,
  }) {
    final context = VerificationContext();
    final data = instance.toColumns(true);
    if (data.containsKey('id')) {
      context.handle(_idMeta, id.isAcceptableOrUnknown(data['id']!, _idMeta));
    } else if (isInserting) {
      context.missing(_idMeta);
    }
    if (data.containsKey('code')) {
      context.handle(
        _codeMeta,
        code.isAcceptableOrUnknown(data['code']!, _codeMeta),
      );
    } else if (isInserting) {
      context.missing(_codeMeta);
    }
    if (data.containsKey('tag_no')) {
      context.handle(
        _tagNoMeta,
        tagNo.isAcceptableOrUnknown(data['tag_no']!, _tagNoMeta),
      );
    }
    if (data.containsKey('location')) {
      context.handle(
        _locationMeta,
        location.isAcceptableOrUnknown(data['location']!, _locationMeta),
      );
    }
    if (data.containsKey('photo_id')) {
      context.handle(
        _photoIdMeta,
        photoId.isAcceptableOrUnknown(data['photo_id']!, _photoIdMeta),
      );
    }
    if (data.containsKey('photo_sha')) {
      context.handle(
        _photoShaMeta,
        photoSha.isAcceptableOrUnknown(data['photo_sha']!, _photoShaMeta),
      );
    }
    if (data.containsKey('photo_version')) {
      context.handle(
        _photoVersionMeta,
        photoVersion.isAcceptableOrUnknown(
          data['photo_version']!,
          _photoVersionMeta,
        ),
      );
    }
    if (data.containsKey('width')) {
      context.handle(
        _widthMeta,
        width.isAcceptableOrUnknown(data['width']!, _widthMeta),
      );
    }
    if (data.containsKey('height')) {
      context.handle(
        _heightMeta,
        height.isAcceptableOrUnknown(data['height']!, _heightMeta),
      );
    }
    return context;
  }

  @override
  Set<GeneratedColumn> get $primaryKey => {id};
  @override
  GroupRow map(Map<String, dynamic> data, {String? tablePrefix}) {
    final effectivePrefix = tablePrefix != null ? '$tablePrefix.' : '';
    return GroupRow(
      id: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}id'],
      )!,
      code: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}code'],
      )!,
      tagNo: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}tag_no'],
      ),
      location: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}location'],
      ),
      photoId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}photo_id'],
      ),
      photoSha: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}photo_sha'],
      ),
      photoVersion: attachedDatabase.typeMapping.read(
        DriftSqlType.int,
        data['${effectivePrefix}photo_version'],
      ),
      width: attachedDatabase.typeMapping.read(
        DriftSqlType.int,
        data['${effectivePrefix}width'],
      ),
      height: attachedDatabase.typeMapping.read(
        DriftSqlType.int,
        data['${effectivePrefix}height'],
      ),
    );
  }

  @override
  $PointGroupsTable createAlias(String alias) {
    return $PointGroupsTable(attachedDatabase, alias);
  }
}

class GroupRow extends DataClass implements Insertable<GroupRow> {
  final String id;
  final String code;
  final String? tagNo;
  final String? location;
  final String? photoId;
  final String? photoSha;
  final int? photoVersion;
  final int? width;
  final int? height;
  const GroupRow({
    required this.id,
    required this.code,
    this.tagNo,
    this.location,
    this.photoId,
    this.photoSha,
    this.photoVersion,
    this.width,
    this.height,
  });
  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    map['id'] = Variable<String>(id);
    map['code'] = Variable<String>(code);
    if (!nullToAbsent || tagNo != null) {
      map['tag_no'] = Variable<String>(tagNo);
    }
    if (!nullToAbsent || location != null) {
      map['location'] = Variable<String>(location);
    }
    if (!nullToAbsent || photoId != null) {
      map['photo_id'] = Variable<String>(photoId);
    }
    if (!nullToAbsent || photoSha != null) {
      map['photo_sha'] = Variable<String>(photoSha);
    }
    if (!nullToAbsent || photoVersion != null) {
      map['photo_version'] = Variable<int>(photoVersion);
    }
    if (!nullToAbsent || width != null) {
      map['width'] = Variable<int>(width);
    }
    if (!nullToAbsent || height != null) {
      map['height'] = Variable<int>(height);
    }
    return map;
  }

  PointGroupsCompanion toCompanion(bool nullToAbsent) {
    return PointGroupsCompanion(
      id: Value(id),
      code: Value(code),
      tagNo: tagNo == null && nullToAbsent
          ? const Value.absent()
          : Value(tagNo),
      location: location == null && nullToAbsent
          ? const Value.absent()
          : Value(location),
      photoId: photoId == null && nullToAbsent
          ? const Value.absent()
          : Value(photoId),
      photoSha: photoSha == null && nullToAbsent
          ? const Value.absent()
          : Value(photoSha),
      photoVersion: photoVersion == null && nullToAbsent
          ? const Value.absent()
          : Value(photoVersion),
      width: width == null && nullToAbsent
          ? const Value.absent()
          : Value(width),
      height: height == null && nullToAbsent
          ? const Value.absent()
          : Value(height),
    );
  }

  factory GroupRow.fromJson(
    Map<String, dynamic> json, {
    ValueSerializer? serializer,
  }) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return GroupRow(
      id: serializer.fromJson<String>(json['id']),
      code: serializer.fromJson<String>(json['code']),
      tagNo: serializer.fromJson<String?>(json['tagNo']),
      location: serializer.fromJson<String?>(json['location']),
      photoId: serializer.fromJson<String?>(json['photoId']),
      photoSha: serializer.fromJson<String?>(json['photoSha']),
      photoVersion: serializer.fromJson<int?>(json['photoVersion']),
      width: serializer.fromJson<int?>(json['width']),
      height: serializer.fromJson<int?>(json['height']),
    );
  }
  @override
  Map<String, dynamic> toJson({ValueSerializer? serializer}) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return <String, dynamic>{
      'id': serializer.toJson<String>(id),
      'code': serializer.toJson<String>(code),
      'tagNo': serializer.toJson<String?>(tagNo),
      'location': serializer.toJson<String?>(location),
      'photoId': serializer.toJson<String?>(photoId),
      'photoSha': serializer.toJson<String?>(photoSha),
      'photoVersion': serializer.toJson<int?>(photoVersion),
      'width': serializer.toJson<int?>(width),
      'height': serializer.toJson<int?>(height),
    };
  }

  GroupRow copyWith({
    String? id,
    String? code,
    Value<String?> tagNo = const Value.absent(),
    Value<String?> location = const Value.absent(),
    Value<String?> photoId = const Value.absent(),
    Value<String?> photoSha = const Value.absent(),
    Value<int?> photoVersion = const Value.absent(),
    Value<int?> width = const Value.absent(),
    Value<int?> height = const Value.absent(),
  }) => GroupRow(
    id: id ?? this.id,
    code: code ?? this.code,
    tagNo: tagNo.present ? tagNo.value : this.tagNo,
    location: location.present ? location.value : this.location,
    photoId: photoId.present ? photoId.value : this.photoId,
    photoSha: photoSha.present ? photoSha.value : this.photoSha,
    photoVersion: photoVersion.present ? photoVersion.value : this.photoVersion,
    width: width.present ? width.value : this.width,
    height: height.present ? height.value : this.height,
  );
  GroupRow copyWithCompanion(PointGroupsCompanion data) {
    return GroupRow(
      id: data.id.present ? data.id.value : this.id,
      code: data.code.present ? data.code.value : this.code,
      tagNo: data.tagNo.present ? data.tagNo.value : this.tagNo,
      location: data.location.present ? data.location.value : this.location,
      photoId: data.photoId.present ? data.photoId.value : this.photoId,
      photoSha: data.photoSha.present ? data.photoSha.value : this.photoSha,
      photoVersion: data.photoVersion.present
          ? data.photoVersion.value
          : this.photoVersion,
      width: data.width.present ? data.width.value : this.width,
      height: data.height.present ? data.height.value : this.height,
    );
  }

  @override
  String toString() {
    return (StringBuffer('GroupRow(')
          ..write('id: $id, ')
          ..write('code: $code, ')
          ..write('tagNo: $tagNo, ')
          ..write('location: $location, ')
          ..write('photoId: $photoId, ')
          ..write('photoSha: $photoSha, ')
          ..write('photoVersion: $photoVersion, ')
          ..write('width: $width, ')
          ..write('height: $height')
          ..write(')'))
        .toString();
  }

  @override
  int get hashCode => Object.hash(
    id,
    code,
    tagNo,
    location,
    photoId,
    photoSha,
    photoVersion,
    width,
    height,
  );
  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      (other is GroupRow &&
          other.id == this.id &&
          other.code == this.code &&
          other.tagNo == this.tagNo &&
          other.location == this.location &&
          other.photoId == this.photoId &&
          other.photoSha == this.photoSha &&
          other.photoVersion == this.photoVersion &&
          other.width == this.width &&
          other.height == this.height);
}

class PointGroupsCompanion extends UpdateCompanion<GroupRow> {
  final Value<String> id;
  final Value<String> code;
  final Value<String?> tagNo;
  final Value<String?> location;
  final Value<String?> photoId;
  final Value<String?> photoSha;
  final Value<int?> photoVersion;
  final Value<int?> width;
  final Value<int?> height;
  final Value<int> rowid;
  const PointGroupsCompanion({
    this.id = const Value.absent(),
    this.code = const Value.absent(),
    this.tagNo = const Value.absent(),
    this.location = const Value.absent(),
    this.photoId = const Value.absent(),
    this.photoSha = const Value.absent(),
    this.photoVersion = const Value.absent(),
    this.width = const Value.absent(),
    this.height = const Value.absent(),
    this.rowid = const Value.absent(),
  });
  PointGroupsCompanion.insert({
    required String id,
    required String code,
    this.tagNo = const Value.absent(),
    this.location = const Value.absent(),
    this.photoId = const Value.absent(),
    this.photoSha = const Value.absent(),
    this.photoVersion = const Value.absent(),
    this.width = const Value.absent(),
    this.height = const Value.absent(),
    this.rowid = const Value.absent(),
  }) : id = Value(id),
       code = Value(code);
  static Insertable<GroupRow> custom({
    Expression<String>? id,
    Expression<String>? code,
    Expression<String>? tagNo,
    Expression<String>? location,
    Expression<String>? photoId,
    Expression<String>? photoSha,
    Expression<int>? photoVersion,
    Expression<int>? width,
    Expression<int>? height,
    Expression<int>? rowid,
  }) {
    return RawValuesInsertable({
      if (id != null) 'id': id,
      if (code != null) 'code': code,
      if (tagNo != null) 'tag_no': tagNo,
      if (location != null) 'location': location,
      if (photoId != null) 'photo_id': photoId,
      if (photoSha != null) 'photo_sha': photoSha,
      if (photoVersion != null) 'photo_version': photoVersion,
      if (width != null) 'width': width,
      if (height != null) 'height': height,
      if (rowid != null) 'rowid': rowid,
    });
  }

  PointGroupsCompanion copyWith({
    Value<String>? id,
    Value<String>? code,
    Value<String?>? tagNo,
    Value<String?>? location,
    Value<String?>? photoId,
    Value<String?>? photoSha,
    Value<int?>? photoVersion,
    Value<int?>? width,
    Value<int?>? height,
    Value<int>? rowid,
  }) {
    return PointGroupsCompanion(
      id: id ?? this.id,
      code: code ?? this.code,
      tagNo: tagNo ?? this.tagNo,
      location: location ?? this.location,
      photoId: photoId ?? this.photoId,
      photoSha: photoSha ?? this.photoSha,
      photoVersion: photoVersion ?? this.photoVersion,
      width: width ?? this.width,
      height: height ?? this.height,
      rowid: rowid ?? this.rowid,
    );
  }

  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    if (id.present) {
      map['id'] = Variable<String>(id.value);
    }
    if (code.present) {
      map['code'] = Variable<String>(code.value);
    }
    if (tagNo.present) {
      map['tag_no'] = Variable<String>(tagNo.value);
    }
    if (location.present) {
      map['location'] = Variable<String>(location.value);
    }
    if (photoId.present) {
      map['photo_id'] = Variable<String>(photoId.value);
    }
    if (photoSha.present) {
      map['photo_sha'] = Variable<String>(photoSha.value);
    }
    if (photoVersion.present) {
      map['photo_version'] = Variable<int>(photoVersion.value);
    }
    if (width.present) {
      map['width'] = Variable<int>(width.value);
    }
    if (height.present) {
      map['height'] = Variable<int>(height.value);
    }
    if (rowid.present) {
      map['rowid'] = Variable<int>(rowid.value);
    }
    return map;
  }

  @override
  String toString() {
    return (StringBuffer('PointGroupsCompanion(')
          ..write('id: $id, ')
          ..write('code: $code, ')
          ..write('tagNo: $tagNo, ')
          ..write('location: $location, ')
          ..write('photoId: $photoId, ')
          ..write('photoSha: $photoSha, ')
          ..write('photoVersion: $photoVersion, ')
          ..write('width: $width, ')
          ..write('height: $height, ')
          ..write('rowid: $rowid')
          ..write(')'))
        .toString();
  }
}

class $InstrumentsTable extends Instruments
    with TableInfo<$InstrumentsTable, InstrumentRow> {
  @override
  final GeneratedDatabase attachedDatabase;
  final String? _alias;
  $InstrumentsTable(this.attachedDatabase, [this._alias]);
  static const VerificationMeta _idMeta = const VerificationMeta('id');
  @override
  late final GeneratedColumn<String> id = GeneratedColumn<String>(
    'id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _modelMeta = const VerificationMeta('model');
  @override
  late final GeneratedColumn<String> model = GeneratedColumn<String>(
    'model',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _serialMeta = const VerificationMeta('serial');
  @override
  late final GeneratedColumn<String> serial = GeneratedColumn<String>(
    'serial',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _detectorTypeMeta = const VerificationMeta(
    'detectorType',
  );
  @override
  late final GeneratedColumn<String> detectorType = GeneratedColumn<String>(
    'detector_type',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant('FID'),
  );
  static const VerificationMeta _driverMeta = const VerificationMeta('driver');
  @override
  late final GeneratedColumn<String> driver = GeneratedColumn<String>(
    'driver',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant('manual'),
  );
  static const VerificationMeta _calibrationDueMeta = const VerificationMeta(
    'calibrationDue',
  );
  @override
  late final GeneratedColumn<String> calibrationDue = GeneratedColumn<String>(
    'calibration_due',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  @override
  List<GeneratedColumn> get $columns => [
    id,
    model,
    serial,
    detectorType,
    driver,
    calibrationDue,
  ];
  @override
  String get aliasedName => _alias ?? actualTableName;
  @override
  String get actualTableName => $name;
  static const String $name = 'instruments';
  @override
  VerificationContext validateIntegrity(
    Insertable<InstrumentRow> instance, {
    bool isInserting = false,
  }) {
    final context = VerificationContext();
    final data = instance.toColumns(true);
    if (data.containsKey('id')) {
      context.handle(_idMeta, id.isAcceptableOrUnknown(data['id']!, _idMeta));
    } else if (isInserting) {
      context.missing(_idMeta);
    }
    if (data.containsKey('model')) {
      context.handle(
        _modelMeta,
        model.isAcceptableOrUnknown(data['model']!, _modelMeta),
      );
    } else if (isInserting) {
      context.missing(_modelMeta);
    }
    if (data.containsKey('serial')) {
      context.handle(
        _serialMeta,
        serial.isAcceptableOrUnknown(data['serial']!, _serialMeta),
      );
    }
    if (data.containsKey('detector_type')) {
      context.handle(
        _detectorTypeMeta,
        detectorType.isAcceptableOrUnknown(
          data['detector_type']!,
          _detectorTypeMeta,
        ),
      );
    }
    if (data.containsKey('driver')) {
      context.handle(
        _driverMeta,
        driver.isAcceptableOrUnknown(data['driver']!, _driverMeta),
      );
    }
    if (data.containsKey('calibration_due')) {
      context.handle(
        _calibrationDueMeta,
        calibrationDue.isAcceptableOrUnknown(
          data['calibration_due']!,
          _calibrationDueMeta,
        ),
      );
    }
    return context;
  }

  @override
  Set<GeneratedColumn> get $primaryKey => {id};
  @override
  InstrumentRow map(Map<String, dynamic> data, {String? tablePrefix}) {
    final effectivePrefix = tablePrefix != null ? '$tablePrefix.' : '';
    return InstrumentRow(
      id: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}id'],
      )!,
      model: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}model'],
      )!,
      serial: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}serial'],
      )!,
      detectorType: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}detector_type'],
      )!,
      driver: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}driver'],
      )!,
      calibrationDue: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}calibration_due'],
      ),
    );
  }

  @override
  $InstrumentsTable createAlias(String alias) {
    return $InstrumentsTable(attachedDatabase, alias);
  }
}

class InstrumentRow extends DataClass implements Insertable<InstrumentRow> {
  final String id;
  final String model;
  final String serial;
  final String detectorType;
  final String driver;
  final String? calibrationDue;
  const InstrumentRow({
    required this.id,
    required this.model,
    required this.serial,
    required this.detectorType,
    required this.driver,
    this.calibrationDue,
  });
  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    map['id'] = Variable<String>(id);
    map['model'] = Variable<String>(model);
    map['serial'] = Variable<String>(serial);
    map['detector_type'] = Variable<String>(detectorType);
    map['driver'] = Variable<String>(driver);
    if (!nullToAbsent || calibrationDue != null) {
      map['calibration_due'] = Variable<String>(calibrationDue);
    }
    return map;
  }

  InstrumentsCompanion toCompanion(bool nullToAbsent) {
    return InstrumentsCompanion(
      id: Value(id),
      model: Value(model),
      serial: Value(serial),
      detectorType: Value(detectorType),
      driver: Value(driver),
      calibrationDue: calibrationDue == null && nullToAbsent
          ? const Value.absent()
          : Value(calibrationDue),
    );
  }

  factory InstrumentRow.fromJson(
    Map<String, dynamic> json, {
    ValueSerializer? serializer,
  }) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return InstrumentRow(
      id: serializer.fromJson<String>(json['id']),
      model: serializer.fromJson<String>(json['model']),
      serial: serializer.fromJson<String>(json['serial']),
      detectorType: serializer.fromJson<String>(json['detectorType']),
      driver: serializer.fromJson<String>(json['driver']),
      calibrationDue: serializer.fromJson<String?>(json['calibrationDue']),
    );
  }
  @override
  Map<String, dynamic> toJson({ValueSerializer? serializer}) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return <String, dynamic>{
      'id': serializer.toJson<String>(id),
      'model': serializer.toJson<String>(model),
      'serial': serializer.toJson<String>(serial),
      'detectorType': serializer.toJson<String>(detectorType),
      'driver': serializer.toJson<String>(driver),
      'calibrationDue': serializer.toJson<String?>(calibrationDue),
    };
  }

  InstrumentRow copyWith({
    String? id,
    String? model,
    String? serial,
    String? detectorType,
    String? driver,
    Value<String?> calibrationDue = const Value.absent(),
  }) => InstrumentRow(
    id: id ?? this.id,
    model: model ?? this.model,
    serial: serial ?? this.serial,
    detectorType: detectorType ?? this.detectorType,
    driver: driver ?? this.driver,
    calibrationDue: calibrationDue.present
        ? calibrationDue.value
        : this.calibrationDue,
  );
  InstrumentRow copyWithCompanion(InstrumentsCompanion data) {
    return InstrumentRow(
      id: data.id.present ? data.id.value : this.id,
      model: data.model.present ? data.model.value : this.model,
      serial: data.serial.present ? data.serial.value : this.serial,
      detectorType: data.detectorType.present
          ? data.detectorType.value
          : this.detectorType,
      driver: data.driver.present ? data.driver.value : this.driver,
      calibrationDue: data.calibrationDue.present
          ? data.calibrationDue.value
          : this.calibrationDue,
    );
  }

  @override
  String toString() {
    return (StringBuffer('InstrumentRow(')
          ..write('id: $id, ')
          ..write('model: $model, ')
          ..write('serial: $serial, ')
          ..write('detectorType: $detectorType, ')
          ..write('driver: $driver, ')
          ..write('calibrationDue: $calibrationDue')
          ..write(')'))
        .toString();
  }

  @override
  int get hashCode =>
      Object.hash(id, model, serial, detectorType, driver, calibrationDue);
  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      (other is InstrumentRow &&
          other.id == this.id &&
          other.model == this.model &&
          other.serial == this.serial &&
          other.detectorType == this.detectorType &&
          other.driver == this.driver &&
          other.calibrationDue == this.calibrationDue);
}

class InstrumentsCompanion extends UpdateCompanion<InstrumentRow> {
  final Value<String> id;
  final Value<String> model;
  final Value<String> serial;
  final Value<String> detectorType;
  final Value<String> driver;
  final Value<String?> calibrationDue;
  final Value<int> rowid;
  const InstrumentsCompanion({
    this.id = const Value.absent(),
    this.model = const Value.absent(),
    this.serial = const Value.absent(),
    this.detectorType = const Value.absent(),
    this.driver = const Value.absent(),
    this.calibrationDue = const Value.absent(),
    this.rowid = const Value.absent(),
  });
  InstrumentsCompanion.insert({
    required String id,
    required String model,
    this.serial = const Value.absent(),
    this.detectorType = const Value.absent(),
    this.driver = const Value.absent(),
    this.calibrationDue = const Value.absent(),
    this.rowid = const Value.absent(),
  }) : id = Value(id),
       model = Value(model);
  static Insertable<InstrumentRow> custom({
    Expression<String>? id,
    Expression<String>? model,
    Expression<String>? serial,
    Expression<String>? detectorType,
    Expression<String>? driver,
    Expression<String>? calibrationDue,
    Expression<int>? rowid,
  }) {
    return RawValuesInsertable({
      if (id != null) 'id': id,
      if (model != null) 'model': model,
      if (serial != null) 'serial': serial,
      if (detectorType != null) 'detector_type': detectorType,
      if (driver != null) 'driver': driver,
      if (calibrationDue != null) 'calibration_due': calibrationDue,
      if (rowid != null) 'rowid': rowid,
    });
  }

  InstrumentsCompanion copyWith({
    Value<String>? id,
    Value<String>? model,
    Value<String>? serial,
    Value<String>? detectorType,
    Value<String>? driver,
    Value<String?>? calibrationDue,
    Value<int>? rowid,
  }) {
    return InstrumentsCompanion(
      id: id ?? this.id,
      model: model ?? this.model,
      serial: serial ?? this.serial,
      detectorType: detectorType ?? this.detectorType,
      driver: driver ?? this.driver,
      calibrationDue: calibrationDue ?? this.calibrationDue,
      rowid: rowid ?? this.rowid,
    );
  }

  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    if (id.present) {
      map['id'] = Variable<String>(id.value);
    }
    if (model.present) {
      map['model'] = Variable<String>(model.value);
    }
    if (serial.present) {
      map['serial'] = Variable<String>(serial.value);
    }
    if (detectorType.present) {
      map['detector_type'] = Variable<String>(detectorType.value);
    }
    if (driver.present) {
      map['driver'] = Variable<String>(driver.value);
    }
    if (calibrationDue.present) {
      map['calibration_due'] = Variable<String>(calibrationDue.value);
    }
    if (rowid.present) {
      map['rowid'] = Variable<int>(rowid.value);
    }
    return map;
  }

  @override
  String toString() {
    return (StringBuffer('InstrumentsCompanion(')
          ..write('id: $id, ')
          ..write('model: $model, ')
          ..write('serial: $serial, ')
          ..write('detectorType: $detectorType, ')
          ..write('driver: $driver, ')
          ..write('calibrationDue: $calibrationDue, ')
          ..write('rowid: $rowid')
          ..write(')'))
        .toString();
  }
}

class $DetectionsTable extends Detections
    with TableInfo<$DetectionsTable, DetectionRow> {
  @override
  final GeneratedDatabase attachedDatabase;
  final String? _alias;
  $DetectionsTable(this.attachedDatabase, [this._alias]);
  static const VerificationMeta _idMeta = const VerificationMeta('id');
  @override
  late final GeneratedColumn<String> id = GeneratedColumn<String>(
    'id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _userIdMeta = const VerificationMeta('userId');
  @override
  late final GeneratedColumn<String> userId = GeneratedColumn<String>(
    'user_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _taskIdMeta = const VerificationMeta('taskId');
  @override
  late final GeneratedColumn<String> taskId = GeneratedColumn<String>(
    'task_id',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _pointIdMeta = const VerificationMeta(
    'pointId',
  );
  @override
  late final GeneratedColumn<String> pointId = GeneratedColumn<String>(
    'point_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _pointCodeMeta = const VerificationMeta(
    'pointCode',
  );
  @override
  late final GeneratedColumn<String> pointCode = GeneratedColumn<String>(
    'point_code',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _repairIdMeta = const VerificationMeta(
    'repairId',
  );
  @override
  late final GeneratedColumn<String> repairId = GeneratedColumn<String>(
    'repair_id',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _kindMeta = const VerificationMeta('kind');
  @override
  late final GeneratedColumn<String> kind = GeneratedColumn<String>(
    'kind',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _methodMeta = const VerificationMeta('method');
  @override
  late final GeneratedColumn<String> method = GeneratedColumn<String>(
    'method',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _startedAtMeta = const VerificationMeta(
    'startedAt',
  );
  @override
  late final GeneratedColumn<DateTime> startedAt = GeneratedColumn<DateTime>(
    'started_at',
    aliasedName,
    false,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _endedAtMeta = const VerificationMeta(
    'endedAt',
  );
  @override
  late final GeneratedColumn<DateTime> endedAt = GeneratedColumn<DateTime>(
    'ended_at',
    aliasedName,
    false,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _instrumentIdMeta = const VerificationMeta(
    'instrumentId',
  );
  @override
  late final GeneratedColumn<String> instrumentId = GeneratedColumn<String>(
    'instrument_id',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _readingMeta = const VerificationMeta(
    'reading',
  );
  @override
  late final GeneratedColumn<double> reading = GeneratedColumn<double>(
    'reading',
    aliasedName,
    true,
    type: DriftSqlType.double,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _backgroundMeta = const VerificationMeta(
    'background',
  );
  @override
  late final GeneratedColumn<double> background = GeneratedColumn<double>(
    'background',
    aliasedName,
    true,
    type: DriftSqlType.double,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _dilutionMeta = const VerificationMeta(
    'dilution',
  );
  @override
  late final GeneratedColumn<double> dilution = GeneratedColumn<double>(
    'dilution',
    aliasedName,
    false,
    type: DriftSqlType.double,
    requiredDuringInsert: false,
    defaultValue: const Constant(1.0),
  );
  static const VerificationMeta _flameoutMeta = const VerificationMeta(
    'flameout',
  );
  @override
  late final GeneratedColumn<bool> flameout = GeneratedColumn<bool>(
    'flameout',
    aliasedName,
    false,
    type: DriftSqlType.bool,
    requiredDuringInsert: false,
    defaultConstraints: GeneratedColumn.constraintIsAlways(
      'CHECK ("flameout" IN (0, 1))',
    ),
    defaultValue: const Constant(false),
  );
  static const VerificationMeta _visualLeakMeta = const VerificationMeta(
    'visualLeak',
  );
  @override
  late final GeneratedColumn<bool> visualLeak = GeneratedColumn<bool>(
    'visual_leak',
    aliasedName,
    true,
    type: DriftSqlType.bool,
    requiredDuringInsert: false,
    defaultConstraints: GeneratedColumn.constraintIsAlways(
      'CHECK ("visual_leak" IN (0, 1))',
    ),
  );
  static const VerificationMeta _sourceLevelMeta = const VerificationMeta(
    'sourceLevel',
  );
  @override
  late final GeneratedColumn<String> sourceLevel = GeneratedColumn<String>(
    'source_level',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _rawJsonMeta = const VerificationMeta(
    'rawJson',
  );
  @override
  late final GeneratedColumn<String> rawJson = GeneratedColumn<String>(
    'raw_json',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _latMeta = const VerificationMeta('lat');
  @override
  late final GeneratedColumn<double> lat = GeneratedColumn<double>(
    'lat',
    aliasedName,
    true,
    type: DriftSqlType.double,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _lonMeta = const VerificationMeta('lon');
  @override
  late final GeneratedColumn<double> lon = GeneratedColumn<double>(
    'lon',
    aliasedName,
    true,
    type: DriftSqlType.double,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _photoPathMeta = const VerificationMeta(
    'photoPath',
  );
  @override
  late final GeneratedColumn<String> photoPath = GeneratedColumn<String>(
    'photo_path',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _photoShaMeta = const VerificationMeta(
    'photoSha',
  );
  @override
  late final GeneratedColumn<String> photoSha = GeneratedColumn<String>(
    'photo_sha',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _noteMeta = const VerificationMeta('note');
  @override
  late final GeneratedColumn<String> note = GeneratedColumn<String>(
    'note',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _createdAtMeta = const VerificationMeta(
    'createdAt',
  );
  @override
  late final GeneratedColumn<DateTime> createdAt = GeneratedColumn<DateTime>(
    'created_at',
    aliasedName,
    false,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _statusMeta = const VerificationMeta('status');
  @override
  late final GeneratedColumn<String> status = GeneratedColumn<String>(
    'status',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant('pending'),
  );
  static const VerificationMeta _resultJsonMeta = const VerificationMeta(
    'resultJson',
  );
  @override
  late final GeneratedColumn<String> resultJson = GeneratedColumn<String>(
    'result_json',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _errorMeta = const VerificationMeta('error');
  @override
  late final GeneratedColumn<String> error = GeneratedColumn<String>(
    'error',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  @override
  List<GeneratedColumn> get $columns => [
    id,
    userId,
    taskId,
    pointId,
    pointCode,
    repairId,
    kind,
    method,
    startedAt,
    endedAt,
    instrumentId,
    reading,
    background,
    dilution,
    flameout,
    visualLeak,
    sourceLevel,
    rawJson,
    lat,
    lon,
    photoPath,
    photoSha,
    note,
    createdAt,
    status,
    resultJson,
    error,
  ];
  @override
  String get aliasedName => _alias ?? actualTableName;
  @override
  String get actualTableName => $name;
  static const String $name = 'detections';
  @override
  VerificationContext validateIntegrity(
    Insertable<DetectionRow> instance, {
    bool isInserting = false,
  }) {
    final context = VerificationContext();
    final data = instance.toColumns(true);
    if (data.containsKey('id')) {
      context.handle(_idMeta, id.isAcceptableOrUnknown(data['id']!, _idMeta));
    } else if (isInserting) {
      context.missing(_idMeta);
    }
    if (data.containsKey('user_id')) {
      context.handle(
        _userIdMeta,
        userId.isAcceptableOrUnknown(data['user_id']!, _userIdMeta),
      );
    } else if (isInserting) {
      context.missing(_userIdMeta);
    }
    if (data.containsKey('task_id')) {
      context.handle(
        _taskIdMeta,
        taskId.isAcceptableOrUnknown(data['task_id']!, _taskIdMeta),
      );
    }
    if (data.containsKey('point_id')) {
      context.handle(
        _pointIdMeta,
        pointId.isAcceptableOrUnknown(data['point_id']!, _pointIdMeta),
      );
    } else if (isInserting) {
      context.missing(_pointIdMeta);
    }
    if (data.containsKey('point_code')) {
      context.handle(
        _pointCodeMeta,
        pointCode.isAcceptableOrUnknown(data['point_code']!, _pointCodeMeta),
      );
    }
    if (data.containsKey('repair_id')) {
      context.handle(
        _repairIdMeta,
        repairId.isAcceptableOrUnknown(data['repair_id']!, _repairIdMeta),
      );
    }
    if (data.containsKey('kind')) {
      context.handle(
        _kindMeta,
        kind.isAcceptableOrUnknown(data['kind']!, _kindMeta),
      );
    } else if (isInserting) {
      context.missing(_kindMeta);
    }
    if (data.containsKey('method')) {
      context.handle(
        _methodMeta,
        method.isAcceptableOrUnknown(data['method']!, _methodMeta),
      );
    } else if (isInserting) {
      context.missing(_methodMeta);
    }
    if (data.containsKey('started_at')) {
      context.handle(
        _startedAtMeta,
        startedAt.isAcceptableOrUnknown(data['started_at']!, _startedAtMeta),
      );
    } else if (isInserting) {
      context.missing(_startedAtMeta);
    }
    if (data.containsKey('ended_at')) {
      context.handle(
        _endedAtMeta,
        endedAt.isAcceptableOrUnknown(data['ended_at']!, _endedAtMeta),
      );
    } else if (isInserting) {
      context.missing(_endedAtMeta);
    }
    if (data.containsKey('instrument_id')) {
      context.handle(
        _instrumentIdMeta,
        instrumentId.isAcceptableOrUnknown(
          data['instrument_id']!,
          _instrumentIdMeta,
        ),
      );
    }
    if (data.containsKey('reading')) {
      context.handle(
        _readingMeta,
        reading.isAcceptableOrUnknown(data['reading']!, _readingMeta),
      );
    }
    if (data.containsKey('background')) {
      context.handle(
        _backgroundMeta,
        background.isAcceptableOrUnknown(data['background']!, _backgroundMeta),
      );
    }
    if (data.containsKey('dilution')) {
      context.handle(
        _dilutionMeta,
        dilution.isAcceptableOrUnknown(data['dilution']!, _dilutionMeta),
      );
    }
    if (data.containsKey('flameout')) {
      context.handle(
        _flameoutMeta,
        flameout.isAcceptableOrUnknown(data['flameout']!, _flameoutMeta),
      );
    }
    if (data.containsKey('visual_leak')) {
      context.handle(
        _visualLeakMeta,
        visualLeak.isAcceptableOrUnknown(data['visual_leak']!, _visualLeakMeta),
      );
    }
    if (data.containsKey('source_level')) {
      context.handle(
        _sourceLevelMeta,
        sourceLevel.isAcceptableOrUnknown(
          data['source_level']!,
          _sourceLevelMeta,
        ),
      );
    } else if (isInserting) {
      context.missing(_sourceLevelMeta);
    }
    if (data.containsKey('raw_json')) {
      context.handle(
        _rawJsonMeta,
        rawJson.isAcceptableOrUnknown(data['raw_json']!, _rawJsonMeta),
      );
    }
    if (data.containsKey('lat')) {
      context.handle(
        _latMeta,
        lat.isAcceptableOrUnknown(data['lat']!, _latMeta),
      );
    }
    if (data.containsKey('lon')) {
      context.handle(
        _lonMeta,
        lon.isAcceptableOrUnknown(data['lon']!, _lonMeta),
      );
    }
    if (data.containsKey('photo_path')) {
      context.handle(
        _photoPathMeta,
        photoPath.isAcceptableOrUnknown(data['photo_path']!, _photoPathMeta),
      );
    }
    if (data.containsKey('photo_sha')) {
      context.handle(
        _photoShaMeta,
        photoSha.isAcceptableOrUnknown(data['photo_sha']!, _photoShaMeta),
      );
    }
    if (data.containsKey('note')) {
      context.handle(
        _noteMeta,
        note.isAcceptableOrUnknown(data['note']!, _noteMeta),
      );
    }
    if (data.containsKey('created_at')) {
      context.handle(
        _createdAtMeta,
        createdAt.isAcceptableOrUnknown(data['created_at']!, _createdAtMeta),
      );
    } else if (isInserting) {
      context.missing(_createdAtMeta);
    }
    if (data.containsKey('status')) {
      context.handle(
        _statusMeta,
        status.isAcceptableOrUnknown(data['status']!, _statusMeta),
      );
    }
    if (data.containsKey('result_json')) {
      context.handle(
        _resultJsonMeta,
        resultJson.isAcceptableOrUnknown(data['result_json']!, _resultJsonMeta),
      );
    }
    if (data.containsKey('error')) {
      context.handle(
        _errorMeta,
        error.isAcceptableOrUnknown(data['error']!, _errorMeta),
      );
    }
    return context;
  }

  @override
  Set<GeneratedColumn> get $primaryKey => {id};
  @override
  DetectionRow map(Map<String, dynamic> data, {String? tablePrefix}) {
    final effectivePrefix = tablePrefix != null ? '$tablePrefix.' : '';
    return DetectionRow(
      id: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}id'],
      )!,
      userId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}user_id'],
      )!,
      taskId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}task_id'],
      ),
      pointId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}point_id'],
      )!,
      pointCode: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}point_code'],
      )!,
      repairId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}repair_id'],
      ),
      kind: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}kind'],
      )!,
      method: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}method'],
      )!,
      startedAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}started_at'],
      )!,
      endedAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}ended_at'],
      )!,
      instrumentId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}instrument_id'],
      ),
      reading: attachedDatabase.typeMapping.read(
        DriftSqlType.double,
        data['${effectivePrefix}reading'],
      ),
      background: attachedDatabase.typeMapping.read(
        DriftSqlType.double,
        data['${effectivePrefix}background'],
      ),
      dilution: attachedDatabase.typeMapping.read(
        DriftSqlType.double,
        data['${effectivePrefix}dilution'],
      )!,
      flameout: attachedDatabase.typeMapping.read(
        DriftSqlType.bool,
        data['${effectivePrefix}flameout'],
      )!,
      visualLeak: attachedDatabase.typeMapping.read(
        DriftSqlType.bool,
        data['${effectivePrefix}visual_leak'],
      ),
      sourceLevel: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}source_level'],
      )!,
      rawJson: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}raw_json'],
      ),
      lat: attachedDatabase.typeMapping.read(
        DriftSqlType.double,
        data['${effectivePrefix}lat'],
      ),
      lon: attachedDatabase.typeMapping.read(
        DriftSqlType.double,
        data['${effectivePrefix}lon'],
      ),
      photoPath: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}photo_path'],
      ),
      photoSha: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}photo_sha'],
      ),
      note: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}note'],
      )!,
      createdAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}created_at'],
      )!,
      status: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}status'],
      )!,
      resultJson: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}result_json'],
      ),
      error: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}error'],
      ),
    );
  }

  @override
  $DetectionsTable createAlias(String alias) {
    return $DetectionsTable(attachedDatabase, alias);
  }
}

class DetectionRow extends DataClass implements Insertable<DetectionRow> {
  final String id;
  final String userId;
  final String? taskId;
  final String pointId;
  final String pointCode;
  final String? repairId;
  final String kind;
  final String method;
  final DateTime startedAt;
  final DateTime endedAt;
  final String? instrumentId;
  final double? reading;
  final double? background;
  final double dilution;
  final bool flameout;
  final bool? visualLeak;
  final String sourceLevel;
  final String? rawJson;
  final double? lat;
  final double? lon;
  final String? photoPath;
  final String? photoSha;
  final String note;
  final DateTime createdAt;
  final String status;
  final String? resultJson;
  final String? error;
  const DetectionRow({
    required this.id,
    required this.userId,
    this.taskId,
    required this.pointId,
    required this.pointCode,
    this.repairId,
    required this.kind,
    required this.method,
    required this.startedAt,
    required this.endedAt,
    this.instrumentId,
    this.reading,
    this.background,
    required this.dilution,
    required this.flameout,
    this.visualLeak,
    required this.sourceLevel,
    this.rawJson,
    this.lat,
    this.lon,
    this.photoPath,
    this.photoSha,
    required this.note,
    required this.createdAt,
    required this.status,
    this.resultJson,
    this.error,
  });
  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    map['id'] = Variable<String>(id);
    map['user_id'] = Variable<String>(userId);
    if (!nullToAbsent || taskId != null) {
      map['task_id'] = Variable<String>(taskId);
    }
    map['point_id'] = Variable<String>(pointId);
    map['point_code'] = Variable<String>(pointCode);
    if (!nullToAbsent || repairId != null) {
      map['repair_id'] = Variable<String>(repairId);
    }
    map['kind'] = Variable<String>(kind);
    map['method'] = Variable<String>(method);
    map['started_at'] = Variable<DateTime>(startedAt);
    map['ended_at'] = Variable<DateTime>(endedAt);
    if (!nullToAbsent || instrumentId != null) {
      map['instrument_id'] = Variable<String>(instrumentId);
    }
    if (!nullToAbsent || reading != null) {
      map['reading'] = Variable<double>(reading);
    }
    if (!nullToAbsent || background != null) {
      map['background'] = Variable<double>(background);
    }
    map['dilution'] = Variable<double>(dilution);
    map['flameout'] = Variable<bool>(flameout);
    if (!nullToAbsent || visualLeak != null) {
      map['visual_leak'] = Variable<bool>(visualLeak);
    }
    map['source_level'] = Variable<String>(sourceLevel);
    if (!nullToAbsent || rawJson != null) {
      map['raw_json'] = Variable<String>(rawJson);
    }
    if (!nullToAbsent || lat != null) {
      map['lat'] = Variable<double>(lat);
    }
    if (!nullToAbsent || lon != null) {
      map['lon'] = Variable<double>(lon);
    }
    if (!nullToAbsent || photoPath != null) {
      map['photo_path'] = Variable<String>(photoPath);
    }
    if (!nullToAbsent || photoSha != null) {
      map['photo_sha'] = Variable<String>(photoSha);
    }
    map['note'] = Variable<String>(note);
    map['created_at'] = Variable<DateTime>(createdAt);
    map['status'] = Variable<String>(status);
    if (!nullToAbsent || resultJson != null) {
      map['result_json'] = Variable<String>(resultJson);
    }
    if (!nullToAbsent || error != null) {
      map['error'] = Variable<String>(error);
    }
    return map;
  }

  DetectionsCompanion toCompanion(bool nullToAbsent) {
    return DetectionsCompanion(
      id: Value(id),
      userId: Value(userId),
      taskId: taskId == null && nullToAbsent
          ? const Value.absent()
          : Value(taskId),
      pointId: Value(pointId),
      pointCode: Value(pointCode),
      repairId: repairId == null && nullToAbsent
          ? const Value.absent()
          : Value(repairId),
      kind: Value(kind),
      method: Value(method),
      startedAt: Value(startedAt),
      endedAt: Value(endedAt),
      instrumentId: instrumentId == null && nullToAbsent
          ? const Value.absent()
          : Value(instrumentId),
      reading: reading == null && nullToAbsent
          ? const Value.absent()
          : Value(reading),
      background: background == null && nullToAbsent
          ? const Value.absent()
          : Value(background),
      dilution: Value(dilution),
      flameout: Value(flameout),
      visualLeak: visualLeak == null && nullToAbsent
          ? const Value.absent()
          : Value(visualLeak),
      sourceLevel: Value(sourceLevel),
      rawJson: rawJson == null && nullToAbsent
          ? const Value.absent()
          : Value(rawJson),
      lat: lat == null && nullToAbsent ? const Value.absent() : Value(lat),
      lon: lon == null && nullToAbsent ? const Value.absent() : Value(lon),
      photoPath: photoPath == null && nullToAbsent
          ? const Value.absent()
          : Value(photoPath),
      photoSha: photoSha == null && nullToAbsent
          ? const Value.absent()
          : Value(photoSha),
      note: Value(note),
      createdAt: Value(createdAt),
      status: Value(status),
      resultJson: resultJson == null && nullToAbsent
          ? const Value.absent()
          : Value(resultJson),
      error: error == null && nullToAbsent
          ? const Value.absent()
          : Value(error),
    );
  }

  factory DetectionRow.fromJson(
    Map<String, dynamic> json, {
    ValueSerializer? serializer,
  }) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return DetectionRow(
      id: serializer.fromJson<String>(json['id']),
      userId: serializer.fromJson<String>(json['userId']),
      taskId: serializer.fromJson<String?>(json['taskId']),
      pointId: serializer.fromJson<String>(json['pointId']),
      pointCode: serializer.fromJson<String>(json['pointCode']),
      repairId: serializer.fromJson<String?>(json['repairId']),
      kind: serializer.fromJson<String>(json['kind']),
      method: serializer.fromJson<String>(json['method']),
      startedAt: serializer.fromJson<DateTime>(json['startedAt']),
      endedAt: serializer.fromJson<DateTime>(json['endedAt']),
      instrumentId: serializer.fromJson<String?>(json['instrumentId']),
      reading: serializer.fromJson<double?>(json['reading']),
      background: serializer.fromJson<double?>(json['background']),
      dilution: serializer.fromJson<double>(json['dilution']),
      flameout: serializer.fromJson<bool>(json['flameout']),
      visualLeak: serializer.fromJson<bool?>(json['visualLeak']),
      sourceLevel: serializer.fromJson<String>(json['sourceLevel']),
      rawJson: serializer.fromJson<String?>(json['rawJson']),
      lat: serializer.fromJson<double?>(json['lat']),
      lon: serializer.fromJson<double?>(json['lon']),
      photoPath: serializer.fromJson<String?>(json['photoPath']),
      photoSha: serializer.fromJson<String?>(json['photoSha']),
      note: serializer.fromJson<String>(json['note']),
      createdAt: serializer.fromJson<DateTime>(json['createdAt']),
      status: serializer.fromJson<String>(json['status']),
      resultJson: serializer.fromJson<String?>(json['resultJson']),
      error: serializer.fromJson<String?>(json['error']),
    );
  }
  @override
  Map<String, dynamic> toJson({ValueSerializer? serializer}) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return <String, dynamic>{
      'id': serializer.toJson<String>(id),
      'userId': serializer.toJson<String>(userId),
      'taskId': serializer.toJson<String?>(taskId),
      'pointId': serializer.toJson<String>(pointId),
      'pointCode': serializer.toJson<String>(pointCode),
      'repairId': serializer.toJson<String?>(repairId),
      'kind': serializer.toJson<String>(kind),
      'method': serializer.toJson<String>(method),
      'startedAt': serializer.toJson<DateTime>(startedAt),
      'endedAt': serializer.toJson<DateTime>(endedAt),
      'instrumentId': serializer.toJson<String?>(instrumentId),
      'reading': serializer.toJson<double?>(reading),
      'background': serializer.toJson<double?>(background),
      'dilution': serializer.toJson<double>(dilution),
      'flameout': serializer.toJson<bool>(flameout),
      'visualLeak': serializer.toJson<bool?>(visualLeak),
      'sourceLevel': serializer.toJson<String>(sourceLevel),
      'rawJson': serializer.toJson<String?>(rawJson),
      'lat': serializer.toJson<double?>(lat),
      'lon': serializer.toJson<double?>(lon),
      'photoPath': serializer.toJson<String?>(photoPath),
      'photoSha': serializer.toJson<String?>(photoSha),
      'note': serializer.toJson<String>(note),
      'createdAt': serializer.toJson<DateTime>(createdAt),
      'status': serializer.toJson<String>(status),
      'resultJson': serializer.toJson<String?>(resultJson),
      'error': serializer.toJson<String?>(error),
    };
  }

  DetectionRow copyWith({
    String? id,
    String? userId,
    Value<String?> taskId = const Value.absent(),
    String? pointId,
    String? pointCode,
    Value<String?> repairId = const Value.absent(),
    String? kind,
    String? method,
    DateTime? startedAt,
    DateTime? endedAt,
    Value<String?> instrumentId = const Value.absent(),
    Value<double?> reading = const Value.absent(),
    Value<double?> background = const Value.absent(),
    double? dilution,
    bool? flameout,
    Value<bool?> visualLeak = const Value.absent(),
    String? sourceLevel,
    Value<String?> rawJson = const Value.absent(),
    Value<double?> lat = const Value.absent(),
    Value<double?> lon = const Value.absent(),
    Value<String?> photoPath = const Value.absent(),
    Value<String?> photoSha = const Value.absent(),
    String? note,
    DateTime? createdAt,
    String? status,
    Value<String?> resultJson = const Value.absent(),
    Value<String?> error = const Value.absent(),
  }) => DetectionRow(
    id: id ?? this.id,
    userId: userId ?? this.userId,
    taskId: taskId.present ? taskId.value : this.taskId,
    pointId: pointId ?? this.pointId,
    pointCode: pointCode ?? this.pointCode,
    repairId: repairId.present ? repairId.value : this.repairId,
    kind: kind ?? this.kind,
    method: method ?? this.method,
    startedAt: startedAt ?? this.startedAt,
    endedAt: endedAt ?? this.endedAt,
    instrumentId: instrumentId.present ? instrumentId.value : this.instrumentId,
    reading: reading.present ? reading.value : this.reading,
    background: background.present ? background.value : this.background,
    dilution: dilution ?? this.dilution,
    flameout: flameout ?? this.flameout,
    visualLeak: visualLeak.present ? visualLeak.value : this.visualLeak,
    sourceLevel: sourceLevel ?? this.sourceLevel,
    rawJson: rawJson.present ? rawJson.value : this.rawJson,
    lat: lat.present ? lat.value : this.lat,
    lon: lon.present ? lon.value : this.lon,
    photoPath: photoPath.present ? photoPath.value : this.photoPath,
    photoSha: photoSha.present ? photoSha.value : this.photoSha,
    note: note ?? this.note,
    createdAt: createdAt ?? this.createdAt,
    status: status ?? this.status,
    resultJson: resultJson.present ? resultJson.value : this.resultJson,
    error: error.present ? error.value : this.error,
  );
  DetectionRow copyWithCompanion(DetectionsCompanion data) {
    return DetectionRow(
      id: data.id.present ? data.id.value : this.id,
      userId: data.userId.present ? data.userId.value : this.userId,
      taskId: data.taskId.present ? data.taskId.value : this.taskId,
      pointId: data.pointId.present ? data.pointId.value : this.pointId,
      pointCode: data.pointCode.present ? data.pointCode.value : this.pointCode,
      repairId: data.repairId.present ? data.repairId.value : this.repairId,
      kind: data.kind.present ? data.kind.value : this.kind,
      method: data.method.present ? data.method.value : this.method,
      startedAt: data.startedAt.present ? data.startedAt.value : this.startedAt,
      endedAt: data.endedAt.present ? data.endedAt.value : this.endedAt,
      instrumentId: data.instrumentId.present
          ? data.instrumentId.value
          : this.instrumentId,
      reading: data.reading.present ? data.reading.value : this.reading,
      background: data.background.present
          ? data.background.value
          : this.background,
      dilution: data.dilution.present ? data.dilution.value : this.dilution,
      flameout: data.flameout.present ? data.flameout.value : this.flameout,
      visualLeak: data.visualLeak.present
          ? data.visualLeak.value
          : this.visualLeak,
      sourceLevel: data.sourceLevel.present
          ? data.sourceLevel.value
          : this.sourceLevel,
      rawJson: data.rawJson.present ? data.rawJson.value : this.rawJson,
      lat: data.lat.present ? data.lat.value : this.lat,
      lon: data.lon.present ? data.lon.value : this.lon,
      photoPath: data.photoPath.present ? data.photoPath.value : this.photoPath,
      photoSha: data.photoSha.present ? data.photoSha.value : this.photoSha,
      note: data.note.present ? data.note.value : this.note,
      createdAt: data.createdAt.present ? data.createdAt.value : this.createdAt,
      status: data.status.present ? data.status.value : this.status,
      resultJson: data.resultJson.present
          ? data.resultJson.value
          : this.resultJson,
      error: data.error.present ? data.error.value : this.error,
    );
  }

  @override
  String toString() {
    return (StringBuffer('DetectionRow(')
          ..write('id: $id, ')
          ..write('userId: $userId, ')
          ..write('taskId: $taskId, ')
          ..write('pointId: $pointId, ')
          ..write('pointCode: $pointCode, ')
          ..write('repairId: $repairId, ')
          ..write('kind: $kind, ')
          ..write('method: $method, ')
          ..write('startedAt: $startedAt, ')
          ..write('endedAt: $endedAt, ')
          ..write('instrumentId: $instrumentId, ')
          ..write('reading: $reading, ')
          ..write('background: $background, ')
          ..write('dilution: $dilution, ')
          ..write('flameout: $flameout, ')
          ..write('visualLeak: $visualLeak, ')
          ..write('sourceLevel: $sourceLevel, ')
          ..write('rawJson: $rawJson, ')
          ..write('lat: $lat, ')
          ..write('lon: $lon, ')
          ..write('photoPath: $photoPath, ')
          ..write('photoSha: $photoSha, ')
          ..write('note: $note, ')
          ..write('createdAt: $createdAt, ')
          ..write('status: $status, ')
          ..write('resultJson: $resultJson, ')
          ..write('error: $error')
          ..write(')'))
        .toString();
  }

  @override
  int get hashCode => Object.hashAll([
    id,
    userId,
    taskId,
    pointId,
    pointCode,
    repairId,
    kind,
    method,
    startedAt,
    endedAt,
    instrumentId,
    reading,
    background,
    dilution,
    flameout,
    visualLeak,
    sourceLevel,
    rawJson,
    lat,
    lon,
    photoPath,
    photoSha,
    note,
    createdAt,
    status,
    resultJson,
    error,
  ]);
  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      (other is DetectionRow &&
          other.id == this.id &&
          other.userId == this.userId &&
          other.taskId == this.taskId &&
          other.pointId == this.pointId &&
          other.pointCode == this.pointCode &&
          other.repairId == this.repairId &&
          other.kind == this.kind &&
          other.method == this.method &&
          other.startedAt == this.startedAt &&
          other.endedAt == this.endedAt &&
          other.instrumentId == this.instrumentId &&
          other.reading == this.reading &&
          other.background == this.background &&
          other.dilution == this.dilution &&
          other.flameout == this.flameout &&
          other.visualLeak == this.visualLeak &&
          other.sourceLevel == this.sourceLevel &&
          other.rawJson == this.rawJson &&
          other.lat == this.lat &&
          other.lon == this.lon &&
          other.photoPath == this.photoPath &&
          other.photoSha == this.photoSha &&
          other.note == this.note &&
          other.createdAt == this.createdAt &&
          other.status == this.status &&
          other.resultJson == this.resultJson &&
          other.error == this.error);
}

class DetectionsCompanion extends UpdateCompanion<DetectionRow> {
  final Value<String> id;
  final Value<String> userId;
  final Value<String?> taskId;
  final Value<String> pointId;
  final Value<String> pointCode;
  final Value<String?> repairId;
  final Value<String> kind;
  final Value<String> method;
  final Value<DateTime> startedAt;
  final Value<DateTime> endedAt;
  final Value<String?> instrumentId;
  final Value<double?> reading;
  final Value<double?> background;
  final Value<double> dilution;
  final Value<bool> flameout;
  final Value<bool?> visualLeak;
  final Value<String> sourceLevel;
  final Value<String?> rawJson;
  final Value<double?> lat;
  final Value<double?> lon;
  final Value<String?> photoPath;
  final Value<String?> photoSha;
  final Value<String> note;
  final Value<DateTime> createdAt;
  final Value<String> status;
  final Value<String?> resultJson;
  final Value<String?> error;
  final Value<int> rowid;
  const DetectionsCompanion({
    this.id = const Value.absent(),
    this.userId = const Value.absent(),
    this.taskId = const Value.absent(),
    this.pointId = const Value.absent(),
    this.pointCode = const Value.absent(),
    this.repairId = const Value.absent(),
    this.kind = const Value.absent(),
    this.method = const Value.absent(),
    this.startedAt = const Value.absent(),
    this.endedAt = const Value.absent(),
    this.instrumentId = const Value.absent(),
    this.reading = const Value.absent(),
    this.background = const Value.absent(),
    this.dilution = const Value.absent(),
    this.flameout = const Value.absent(),
    this.visualLeak = const Value.absent(),
    this.sourceLevel = const Value.absent(),
    this.rawJson = const Value.absent(),
    this.lat = const Value.absent(),
    this.lon = const Value.absent(),
    this.photoPath = const Value.absent(),
    this.photoSha = const Value.absent(),
    this.note = const Value.absent(),
    this.createdAt = const Value.absent(),
    this.status = const Value.absent(),
    this.resultJson = const Value.absent(),
    this.error = const Value.absent(),
    this.rowid = const Value.absent(),
  });
  DetectionsCompanion.insert({
    required String id,
    required String userId,
    this.taskId = const Value.absent(),
    required String pointId,
    this.pointCode = const Value.absent(),
    this.repairId = const Value.absent(),
    required String kind,
    required String method,
    required DateTime startedAt,
    required DateTime endedAt,
    this.instrumentId = const Value.absent(),
    this.reading = const Value.absent(),
    this.background = const Value.absent(),
    this.dilution = const Value.absent(),
    this.flameout = const Value.absent(),
    this.visualLeak = const Value.absent(),
    required String sourceLevel,
    this.rawJson = const Value.absent(),
    this.lat = const Value.absent(),
    this.lon = const Value.absent(),
    this.photoPath = const Value.absent(),
    this.photoSha = const Value.absent(),
    this.note = const Value.absent(),
    required DateTime createdAt,
    this.status = const Value.absent(),
    this.resultJson = const Value.absent(),
    this.error = const Value.absent(),
    this.rowid = const Value.absent(),
  }) : id = Value(id),
       userId = Value(userId),
       pointId = Value(pointId),
       kind = Value(kind),
       method = Value(method),
       startedAt = Value(startedAt),
       endedAt = Value(endedAt),
       sourceLevel = Value(sourceLevel),
       createdAt = Value(createdAt);
  static Insertable<DetectionRow> custom({
    Expression<String>? id,
    Expression<String>? userId,
    Expression<String>? taskId,
    Expression<String>? pointId,
    Expression<String>? pointCode,
    Expression<String>? repairId,
    Expression<String>? kind,
    Expression<String>? method,
    Expression<DateTime>? startedAt,
    Expression<DateTime>? endedAt,
    Expression<String>? instrumentId,
    Expression<double>? reading,
    Expression<double>? background,
    Expression<double>? dilution,
    Expression<bool>? flameout,
    Expression<bool>? visualLeak,
    Expression<String>? sourceLevel,
    Expression<String>? rawJson,
    Expression<double>? lat,
    Expression<double>? lon,
    Expression<String>? photoPath,
    Expression<String>? photoSha,
    Expression<String>? note,
    Expression<DateTime>? createdAt,
    Expression<String>? status,
    Expression<String>? resultJson,
    Expression<String>? error,
    Expression<int>? rowid,
  }) {
    return RawValuesInsertable({
      if (id != null) 'id': id,
      if (userId != null) 'user_id': userId,
      if (taskId != null) 'task_id': taskId,
      if (pointId != null) 'point_id': pointId,
      if (pointCode != null) 'point_code': pointCode,
      if (repairId != null) 'repair_id': repairId,
      if (kind != null) 'kind': kind,
      if (method != null) 'method': method,
      if (startedAt != null) 'started_at': startedAt,
      if (endedAt != null) 'ended_at': endedAt,
      if (instrumentId != null) 'instrument_id': instrumentId,
      if (reading != null) 'reading': reading,
      if (background != null) 'background': background,
      if (dilution != null) 'dilution': dilution,
      if (flameout != null) 'flameout': flameout,
      if (visualLeak != null) 'visual_leak': visualLeak,
      if (sourceLevel != null) 'source_level': sourceLevel,
      if (rawJson != null) 'raw_json': rawJson,
      if (lat != null) 'lat': lat,
      if (lon != null) 'lon': lon,
      if (photoPath != null) 'photo_path': photoPath,
      if (photoSha != null) 'photo_sha': photoSha,
      if (note != null) 'note': note,
      if (createdAt != null) 'created_at': createdAt,
      if (status != null) 'status': status,
      if (resultJson != null) 'result_json': resultJson,
      if (error != null) 'error': error,
      if (rowid != null) 'rowid': rowid,
    });
  }

  DetectionsCompanion copyWith({
    Value<String>? id,
    Value<String>? userId,
    Value<String?>? taskId,
    Value<String>? pointId,
    Value<String>? pointCode,
    Value<String?>? repairId,
    Value<String>? kind,
    Value<String>? method,
    Value<DateTime>? startedAt,
    Value<DateTime>? endedAt,
    Value<String?>? instrumentId,
    Value<double?>? reading,
    Value<double?>? background,
    Value<double>? dilution,
    Value<bool>? flameout,
    Value<bool?>? visualLeak,
    Value<String>? sourceLevel,
    Value<String?>? rawJson,
    Value<double?>? lat,
    Value<double?>? lon,
    Value<String?>? photoPath,
    Value<String?>? photoSha,
    Value<String>? note,
    Value<DateTime>? createdAt,
    Value<String>? status,
    Value<String?>? resultJson,
    Value<String?>? error,
    Value<int>? rowid,
  }) {
    return DetectionsCompanion(
      id: id ?? this.id,
      userId: userId ?? this.userId,
      taskId: taskId ?? this.taskId,
      pointId: pointId ?? this.pointId,
      pointCode: pointCode ?? this.pointCode,
      repairId: repairId ?? this.repairId,
      kind: kind ?? this.kind,
      method: method ?? this.method,
      startedAt: startedAt ?? this.startedAt,
      endedAt: endedAt ?? this.endedAt,
      instrumentId: instrumentId ?? this.instrumentId,
      reading: reading ?? this.reading,
      background: background ?? this.background,
      dilution: dilution ?? this.dilution,
      flameout: flameout ?? this.flameout,
      visualLeak: visualLeak ?? this.visualLeak,
      sourceLevel: sourceLevel ?? this.sourceLevel,
      rawJson: rawJson ?? this.rawJson,
      lat: lat ?? this.lat,
      lon: lon ?? this.lon,
      photoPath: photoPath ?? this.photoPath,
      photoSha: photoSha ?? this.photoSha,
      note: note ?? this.note,
      createdAt: createdAt ?? this.createdAt,
      status: status ?? this.status,
      resultJson: resultJson ?? this.resultJson,
      error: error ?? this.error,
      rowid: rowid ?? this.rowid,
    );
  }

  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    if (id.present) {
      map['id'] = Variable<String>(id.value);
    }
    if (userId.present) {
      map['user_id'] = Variable<String>(userId.value);
    }
    if (taskId.present) {
      map['task_id'] = Variable<String>(taskId.value);
    }
    if (pointId.present) {
      map['point_id'] = Variable<String>(pointId.value);
    }
    if (pointCode.present) {
      map['point_code'] = Variable<String>(pointCode.value);
    }
    if (repairId.present) {
      map['repair_id'] = Variable<String>(repairId.value);
    }
    if (kind.present) {
      map['kind'] = Variable<String>(kind.value);
    }
    if (method.present) {
      map['method'] = Variable<String>(method.value);
    }
    if (startedAt.present) {
      map['started_at'] = Variable<DateTime>(startedAt.value);
    }
    if (endedAt.present) {
      map['ended_at'] = Variable<DateTime>(endedAt.value);
    }
    if (instrumentId.present) {
      map['instrument_id'] = Variable<String>(instrumentId.value);
    }
    if (reading.present) {
      map['reading'] = Variable<double>(reading.value);
    }
    if (background.present) {
      map['background'] = Variable<double>(background.value);
    }
    if (dilution.present) {
      map['dilution'] = Variable<double>(dilution.value);
    }
    if (flameout.present) {
      map['flameout'] = Variable<bool>(flameout.value);
    }
    if (visualLeak.present) {
      map['visual_leak'] = Variable<bool>(visualLeak.value);
    }
    if (sourceLevel.present) {
      map['source_level'] = Variable<String>(sourceLevel.value);
    }
    if (rawJson.present) {
      map['raw_json'] = Variable<String>(rawJson.value);
    }
    if (lat.present) {
      map['lat'] = Variable<double>(lat.value);
    }
    if (lon.present) {
      map['lon'] = Variable<double>(lon.value);
    }
    if (photoPath.present) {
      map['photo_path'] = Variable<String>(photoPath.value);
    }
    if (photoSha.present) {
      map['photo_sha'] = Variable<String>(photoSha.value);
    }
    if (note.present) {
      map['note'] = Variable<String>(note.value);
    }
    if (createdAt.present) {
      map['created_at'] = Variable<DateTime>(createdAt.value);
    }
    if (status.present) {
      map['status'] = Variable<String>(status.value);
    }
    if (resultJson.present) {
      map['result_json'] = Variable<String>(resultJson.value);
    }
    if (error.present) {
      map['error'] = Variable<String>(error.value);
    }
    if (rowid.present) {
      map['rowid'] = Variable<int>(rowid.value);
    }
    return map;
  }

  @override
  String toString() {
    return (StringBuffer('DetectionsCompanion(')
          ..write('id: $id, ')
          ..write('userId: $userId, ')
          ..write('taskId: $taskId, ')
          ..write('pointId: $pointId, ')
          ..write('pointCode: $pointCode, ')
          ..write('repairId: $repairId, ')
          ..write('kind: $kind, ')
          ..write('method: $method, ')
          ..write('startedAt: $startedAt, ')
          ..write('endedAt: $endedAt, ')
          ..write('instrumentId: $instrumentId, ')
          ..write('reading: $reading, ')
          ..write('background: $background, ')
          ..write('dilution: $dilution, ')
          ..write('flameout: $flameout, ')
          ..write('visualLeak: $visualLeak, ')
          ..write('sourceLevel: $sourceLevel, ')
          ..write('rawJson: $rawJson, ')
          ..write('lat: $lat, ')
          ..write('lon: $lon, ')
          ..write('photoPath: $photoPath, ')
          ..write('photoSha: $photoSha, ')
          ..write('note: $note, ')
          ..write('createdAt: $createdAt, ')
          ..write('status: $status, ')
          ..write('resultJson: $resultJson, ')
          ..write('error: $error, ')
          ..write('rowid: $rowid')
          ..write(')'))
        .toString();
  }
}

class $OutboxTable extends Outbox with TableInfo<$OutboxTable, OutboxItem> {
  @override
  final GeneratedDatabase attachedDatabase;
  final String? _alias;
  $OutboxTable(this.attachedDatabase, [this._alias]);
  static const VerificationMeta _seqMeta = const VerificationMeta('seq');
  @override
  late final GeneratedColumn<int> seq = GeneratedColumn<int>(
    'seq',
    aliasedName,
    false,
    hasAutoIncrement: true,
    type: DriftSqlType.int,
    requiredDuringInsert: false,
    defaultConstraints: GeneratedColumn.constraintIsAlways(
      'PRIMARY KEY AUTOINCREMENT',
    ),
  );
  static const VerificationMeta _userIdMeta = const VerificationMeta('userId');
  @override
  late final GeneratedColumn<String> userId = GeneratedColumn<String>(
    'user_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _kindMeta = const VerificationMeta('kind');
  @override
  late final GeneratedColumn<String> kind = GeneratedColumn<String>(
    'kind',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _refIdMeta = const VerificationMeta('refId');
  @override
  late final GeneratedColumn<String> refId = GeneratedColumn<String>(
    'ref_id',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _pathMeta = const VerificationMeta('path');
  @override
  late final GeneratedColumn<String> path = GeneratedColumn<String>(
    'path',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _bodyMeta = const VerificationMeta('body');
  @override
  late final GeneratedColumn<String> body = GeneratedColumn<String>(
    'body',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _filePathMeta = const VerificationMeta(
    'filePath',
  );
  @override
  late final GeneratedColumn<String> filePath = GeneratedColumn<String>(
    'file_path',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _needsShaMeta = const VerificationMeta(
    'needsSha',
  );
  @override
  late final GeneratedColumn<String> needsSha = GeneratedColumn<String>(
    'needs_sha',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _labelMeta = const VerificationMeta('label');
  @override
  late final GeneratedColumn<String> label = GeneratedColumn<String>(
    'label',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant(''),
  );
  static const VerificationMeta _statusMeta = const VerificationMeta('status');
  @override
  late final GeneratedColumn<String> status = GeneratedColumn<String>(
    'status',
    aliasedName,
    false,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
    defaultValue: const Constant('pending'),
  );
  static const VerificationMeta _attemptsMeta = const VerificationMeta(
    'attempts',
  );
  @override
  late final GeneratedColumn<int> attempts = GeneratedColumn<int>(
    'attempts',
    aliasedName,
    false,
    type: DriftSqlType.int,
    requiredDuringInsert: false,
    defaultValue: const Constant(0),
  );
  static const VerificationMeta _nextAttemptAtMeta = const VerificationMeta(
    'nextAttemptAt',
  );
  @override
  late final GeneratedColumn<DateTime> nextAttemptAt =
      GeneratedColumn<DateTime>(
        'next_attempt_at',
        aliasedName,
        true,
        type: DriftSqlType.dateTime,
        requiredDuringInsert: false,
      );
  static const VerificationMeta _lastErrorMeta = const VerificationMeta(
    'lastError',
  );
  @override
  late final GeneratedColumn<String> lastError = GeneratedColumn<String>(
    'last_error',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _resultJsonMeta = const VerificationMeta(
    'resultJson',
  );
  @override
  late final GeneratedColumn<String> resultJson = GeneratedColumn<String>(
    'result_json',
    aliasedName,
    true,
    type: DriftSqlType.string,
    requiredDuringInsert: false,
  );
  static const VerificationMeta _createdAtMeta = const VerificationMeta(
    'createdAt',
  );
  @override
  late final GeneratedColumn<DateTime> createdAt = GeneratedColumn<DateTime>(
    'created_at',
    aliasedName,
    false,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: true,
  );
  static const VerificationMeta _doneAtMeta = const VerificationMeta('doneAt');
  @override
  late final GeneratedColumn<DateTime> doneAt = GeneratedColumn<DateTime>(
    'done_at',
    aliasedName,
    true,
    type: DriftSqlType.dateTime,
    requiredDuringInsert: false,
  );
  @override
  List<GeneratedColumn> get $columns => [
    seq,
    userId,
    kind,
    refId,
    path,
    body,
    filePath,
    needsSha,
    label,
    status,
    attempts,
    nextAttemptAt,
    lastError,
    resultJson,
    createdAt,
    doneAt,
  ];
  @override
  String get aliasedName => _alias ?? actualTableName;
  @override
  String get actualTableName => $name;
  static const String $name = 'outbox';
  @override
  VerificationContext validateIntegrity(
    Insertable<OutboxItem> instance, {
    bool isInserting = false,
  }) {
    final context = VerificationContext();
    final data = instance.toColumns(true);
    if (data.containsKey('seq')) {
      context.handle(
        _seqMeta,
        seq.isAcceptableOrUnknown(data['seq']!, _seqMeta),
      );
    }
    if (data.containsKey('user_id')) {
      context.handle(
        _userIdMeta,
        userId.isAcceptableOrUnknown(data['user_id']!, _userIdMeta),
      );
    } else if (isInserting) {
      context.missing(_userIdMeta);
    }
    if (data.containsKey('kind')) {
      context.handle(
        _kindMeta,
        kind.isAcceptableOrUnknown(data['kind']!, _kindMeta),
      );
    } else if (isInserting) {
      context.missing(_kindMeta);
    }
    if (data.containsKey('ref_id')) {
      context.handle(
        _refIdMeta,
        refId.isAcceptableOrUnknown(data['ref_id']!, _refIdMeta),
      );
    } else if (isInserting) {
      context.missing(_refIdMeta);
    }
    if (data.containsKey('path')) {
      context.handle(
        _pathMeta,
        path.isAcceptableOrUnknown(data['path']!, _pathMeta),
      );
    }
    if (data.containsKey('body')) {
      context.handle(
        _bodyMeta,
        body.isAcceptableOrUnknown(data['body']!, _bodyMeta),
      );
    }
    if (data.containsKey('file_path')) {
      context.handle(
        _filePathMeta,
        filePath.isAcceptableOrUnknown(data['file_path']!, _filePathMeta),
      );
    }
    if (data.containsKey('needs_sha')) {
      context.handle(
        _needsShaMeta,
        needsSha.isAcceptableOrUnknown(data['needs_sha']!, _needsShaMeta),
      );
    }
    if (data.containsKey('label')) {
      context.handle(
        _labelMeta,
        label.isAcceptableOrUnknown(data['label']!, _labelMeta),
      );
    }
    if (data.containsKey('status')) {
      context.handle(
        _statusMeta,
        status.isAcceptableOrUnknown(data['status']!, _statusMeta),
      );
    }
    if (data.containsKey('attempts')) {
      context.handle(
        _attemptsMeta,
        attempts.isAcceptableOrUnknown(data['attempts']!, _attemptsMeta),
      );
    }
    if (data.containsKey('next_attempt_at')) {
      context.handle(
        _nextAttemptAtMeta,
        nextAttemptAt.isAcceptableOrUnknown(
          data['next_attempt_at']!,
          _nextAttemptAtMeta,
        ),
      );
    }
    if (data.containsKey('last_error')) {
      context.handle(
        _lastErrorMeta,
        lastError.isAcceptableOrUnknown(data['last_error']!, _lastErrorMeta),
      );
    }
    if (data.containsKey('result_json')) {
      context.handle(
        _resultJsonMeta,
        resultJson.isAcceptableOrUnknown(data['result_json']!, _resultJsonMeta),
      );
    }
    if (data.containsKey('created_at')) {
      context.handle(
        _createdAtMeta,
        createdAt.isAcceptableOrUnknown(data['created_at']!, _createdAtMeta),
      );
    } else if (isInserting) {
      context.missing(_createdAtMeta);
    }
    if (data.containsKey('done_at')) {
      context.handle(
        _doneAtMeta,
        doneAt.isAcceptableOrUnknown(data['done_at']!, _doneAtMeta),
      );
    }
    return context;
  }

  @override
  Set<GeneratedColumn> get $primaryKey => {seq};
  @override
  OutboxItem map(Map<String, dynamic> data, {String? tablePrefix}) {
    final effectivePrefix = tablePrefix != null ? '$tablePrefix.' : '';
    return OutboxItem(
      seq: attachedDatabase.typeMapping.read(
        DriftSqlType.int,
        data['${effectivePrefix}seq'],
      )!,
      userId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}user_id'],
      )!,
      kind: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}kind'],
      )!,
      refId: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}ref_id'],
      )!,
      path: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}path'],
      ),
      body: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}body'],
      ),
      filePath: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}file_path'],
      ),
      needsSha: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}needs_sha'],
      ),
      label: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}label'],
      )!,
      status: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}status'],
      )!,
      attempts: attachedDatabase.typeMapping.read(
        DriftSqlType.int,
        data['${effectivePrefix}attempts'],
      )!,
      nextAttemptAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}next_attempt_at'],
      ),
      lastError: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}last_error'],
      ),
      resultJson: attachedDatabase.typeMapping.read(
        DriftSqlType.string,
        data['${effectivePrefix}result_json'],
      ),
      createdAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}created_at'],
      )!,
      doneAt: attachedDatabase.typeMapping.read(
        DriftSqlType.dateTime,
        data['${effectivePrefix}done_at'],
      ),
    );
  }

  @override
  $OutboxTable createAlias(String alias) {
    return $OutboxTable(attachedDatabase, alias);
  }
}

class OutboxItem extends DataClass implements Insertable<OutboxItem> {
  final int seq;
  final String userId;

  /// file, detection, repair_action, qc_check, background, group_photo, marking
  final String kind;

  /// Record UUID; the sha256 for files.
  final String refId;

  /// POST path of a JSON record.
  final String? path;

  /// JSON body of a record (unsigned; detections are signed when sent).
  final String? body;
  final String? filePath;

  /// A file (sha256) that must be uploaded before this record.
  final String? needsSha;
  final String label;

  /// pending, done or rejected
  final String status;
  final int attempts;
  final DateTime? nextAttemptAt;
  final String? lastError;
  final String? resultJson;
  final DateTime createdAt;
  final DateTime? doneAt;
  const OutboxItem({
    required this.seq,
    required this.userId,
    required this.kind,
    required this.refId,
    this.path,
    this.body,
    this.filePath,
    this.needsSha,
    required this.label,
    required this.status,
    required this.attempts,
    this.nextAttemptAt,
    this.lastError,
    this.resultJson,
    required this.createdAt,
    this.doneAt,
  });
  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    map['seq'] = Variable<int>(seq);
    map['user_id'] = Variable<String>(userId);
    map['kind'] = Variable<String>(kind);
    map['ref_id'] = Variable<String>(refId);
    if (!nullToAbsent || path != null) {
      map['path'] = Variable<String>(path);
    }
    if (!nullToAbsent || body != null) {
      map['body'] = Variable<String>(body);
    }
    if (!nullToAbsent || filePath != null) {
      map['file_path'] = Variable<String>(filePath);
    }
    if (!nullToAbsent || needsSha != null) {
      map['needs_sha'] = Variable<String>(needsSha);
    }
    map['label'] = Variable<String>(label);
    map['status'] = Variable<String>(status);
    map['attempts'] = Variable<int>(attempts);
    if (!nullToAbsent || nextAttemptAt != null) {
      map['next_attempt_at'] = Variable<DateTime>(nextAttemptAt);
    }
    if (!nullToAbsent || lastError != null) {
      map['last_error'] = Variable<String>(lastError);
    }
    if (!nullToAbsent || resultJson != null) {
      map['result_json'] = Variable<String>(resultJson);
    }
    map['created_at'] = Variable<DateTime>(createdAt);
    if (!nullToAbsent || doneAt != null) {
      map['done_at'] = Variable<DateTime>(doneAt);
    }
    return map;
  }

  OutboxCompanion toCompanion(bool nullToAbsent) {
    return OutboxCompanion(
      seq: Value(seq),
      userId: Value(userId),
      kind: Value(kind),
      refId: Value(refId),
      path: path == null && nullToAbsent ? const Value.absent() : Value(path),
      body: body == null && nullToAbsent ? const Value.absent() : Value(body),
      filePath: filePath == null && nullToAbsent
          ? const Value.absent()
          : Value(filePath),
      needsSha: needsSha == null && nullToAbsent
          ? const Value.absent()
          : Value(needsSha),
      label: Value(label),
      status: Value(status),
      attempts: Value(attempts),
      nextAttemptAt: nextAttemptAt == null && nullToAbsent
          ? const Value.absent()
          : Value(nextAttemptAt),
      lastError: lastError == null && nullToAbsent
          ? const Value.absent()
          : Value(lastError),
      resultJson: resultJson == null && nullToAbsent
          ? const Value.absent()
          : Value(resultJson),
      createdAt: Value(createdAt),
      doneAt: doneAt == null && nullToAbsent
          ? const Value.absent()
          : Value(doneAt),
    );
  }

  factory OutboxItem.fromJson(
    Map<String, dynamic> json, {
    ValueSerializer? serializer,
  }) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return OutboxItem(
      seq: serializer.fromJson<int>(json['seq']),
      userId: serializer.fromJson<String>(json['userId']),
      kind: serializer.fromJson<String>(json['kind']),
      refId: serializer.fromJson<String>(json['refId']),
      path: serializer.fromJson<String?>(json['path']),
      body: serializer.fromJson<String?>(json['body']),
      filePath: serializer.fromJson<String?>(json['filePath']),
      needsSha: serializer.fromJson<String?>(json['needsSha']),
      label: serializer.fromJson<String>(json['label']),
      status: serializer.fromJson<String>(json['status']),
      attempts: serializer.fromJson<int>(json['attempts']),
      nextAttemptAt: serializer.fromJson<DateTime?>(json['nextAttemptAt']),
      lastError: serializer.fromJson<String?>(json['lastError']),
      resultJson: serializer.fromJson<String?>(json['resultJson']),
      createdAt: serializer.fromJson<DateTime>(json['createdAt']),
      doneAt: serializer.fromJson<DateTime?>(json['doneAt']),
    );
  }
  @override
  Map<String, dynamic> toJson({ValueSerializer? serializer}) {
    serializer ??= driftRuntimeOptions.defaultSerializer;
    return <String, dynamic>{
      'seq': serializer.toJson<int>(seq),
      'userId': serializer.toJson<String>(userId),
      'kind': serializer.toJson<String>(kind),
      'refId': serializer.toJson<String>(refId),
      'path': serializer.toJson<String?>(path),
      'body': serializer.toJson<String?>(body),
      'filePath': serializer.toJson<String?>(filePath),
      'needsSha': serializer.toJson<String?>(needsSha),
      'label': serializer.toJson<String>(label),
      'status': serializer.toJson<String>(status),
      'attempts': serializer.toJson<int>(attempts),
      'nextAttemptAt': serializer.toJson<DateTime?>(nextAttemptAt),
      'lastError': serializer.toJson<String?>(lastError),
      'resultJson': serializer.toJson<String?>(resultJson),
      'createdAt': serializer.toJson<DateTime>(createdAt),
      'doneAt': serializer.toJson<DateTime?>(doneAt),
    };
  }

  OutboxItem copyWith({
    int? seq,
    String? userId,
    String? kind,
    String? refId,
    Value<String?> path = const Value.absent(),
    Value<String?> body = const Value.absent(),
    Value<String?> filePath = const Value.absent(),
    Value<String?> needsSha = const Value.absent(),
    String? label,
    String? status,
    int? attempts,
    Value<DateTime?> nextAttemptAt = const Value.absent(),
    Value<String?> lastError = const Value.absent(),
    Value<String?> resultJson = const Value.absent(),
    DateTime? createdAt,
    Value<DateTime?> doneAt = const Value.absent(),
  }) => OutboxItem(
    seq: seq ?? this.seq,
    userId: userId ?? this.userId,
    kind: kind ?? this.kind,
    refId: refId ?? this.refId,
    path: path.present ? path.value : this.path,
    body: body.present ? body.value : this.body,
    filePath: filePath.present ? filePath.value : this.filePath,
    needsSha: needsSha.present ? needsSha.value : this.needsSha,
    label: label ?? this.label,
    status: status ?? this.status,
    attempts: attempts ?? this.attempts,
    nextAttemptAt: nextAttemptAt.present
        ? nextAttemptAt.value
        : this.nextAttemptAt,
    lastError: lastError.present ? lastError.value : this.lastError,
    resultJson: resultJson.present ? resultJson.value : this.resultJson,
    createdAt: createdAt ?? this.createdAt,
    doneAt: doneAt.present ? doneAt.value : this.doneAt,
  );
  OutboxItem copyWithCompanion(OutboxCompanion data) {
    return OutboxItem(
      seq: data.seq.present ? data.seq.value : this.seq,
      userId: data.userId.present ? data.userId.value : this.userId,
      kind: data.kind.present ? data.kind.value : this.kind,
      refId: data.refId.present ? data.refId.value : this.refId,
      path: data.path.present ? data.path.value : this.path,
      body: data.body.present ? data.body.value : this.body,
      filePath: data.filePath.present ? data.filePath.value : this.filePath,
      needsSha: data.needsSha.present ? data.needsSha.value : this.needsSha,
      label: data.label.present ? data.label.value : this.label,
      status: data.status.present ? data.status.value : this.status,
      attempts: data.attempts.present ? data.attempts.value : this.attempts,
      nextAttemptAt: data.nextAttemptAt.present
          ? data.nextAttemptAt.value
          : this.nextAttemptAt,
      lastError: data.lastError.present ? data.lastError.value : this.lastError,
      resultJson: data.resultJson.present
          ? data.resultJson.value
          : this.resultJson,
      createdAt: data.createdAt.present ? data.createdAt.value : this.createdAt,
      doneAt: data.doneAt.present ? data.doneAt.value : this.doneAt,
    );
  }

  @override
  String toString() {
    return (StringBuffer('OutboxItem(')
          ..write('seq: $seq, ')
          ..write('userId: $userId, ')
          ..write('kind: $kind, ')
          ..write('refId: $refId, ')
          ..write('path: $path, ')
          ..write('body: $body, ')
          ..write('filePath: $filePath, ')
          ..write('needsSha: $needsSha, ')
          ..write('label: $label, ')
          ..write('status: $status, ')
          ..write('attempts: $attempts, ')
          ..write('nextAttemptAt: $nextAttemptAt, ')
          ..write('lastError: $lastError, ')
          ..write('resultJson: $resultJson, ')
          ..write('createdAt: $createdAt, ')
          ..write('doneAt: $doneAt')
          ..write(')'))
        .toString();
  }

  @override
  int get hashCode => Object.hash(
    seq,
    userId,
    kind,
    refId,
    path,
    body,
    filePath,
    needsSha,
    label,
    status,
    attempts,
    nextAttemptAt,
    lastError,
    resultJson,
    createdAt,
    doneAt,
  );
  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      (other is OutboxItem &&
          other.seq == this.seq &&
          other.userId == this.userId &&
          other.kind == this.kind &&
          other.refId == this.refId &&
          other.path == this.path &&
          other.body == this.body &&
          other.filePath == this.filePath &&
          other.needsSha == this.needsSha &&
          other.label == this.label &&
          other.status == this.status &&
          other.attempts == this.attempts &&
          other.nextAttemptAt == this.nextAttemptAt &&
          other.lastError == this.lastError &&
          other.resultJson == this.resultJson &&
          other.createdAt == this.createdAt &&
          other.doneAt == this.doneAt);
}

class OutboxCompanion extends UpdateCompanion<OutboxItem> {
  final Value<int> seq;
  final Value<String> userId;
  final Value<String> kind;
  final Value<String> refId;
  final Value<String?> path;
  final Value<String?> body;
  final Value<String?> filePath;
  final Value<String?> needsSha;
  final Value<String> label;
  final Value<String> status;
  final Value<int> attempts;
  final Value<DateTime?> nextAttemptAt;
  final Value<String?> lastError;
  final Value<String?> resultJson;
  final Value<DateTime> createdAt;
  final Value<DateTime?> doneAt;
  const OutboxCompanion({
    this.seq = const Value.absent(),
    this.userId = const Value.absent(),
    this.kind = const Value.absent(),
    this.refId = const Value.absent(),
    this.path = const Value.absent(),
    this.body = const Value.absent(),
    this.filePath = const Value.absent(),
    this.needsSha = const Value.absent(),
    this.label = const Value.absent(),
    this.status = const Value.absent(),
    this.attempts = const Value.absent(),
    this.nextAttemptAt = const Value.absent(),
    this.lastError = const Value.absent(),
    this.resultJson = const Value.absent(),
    this.createdAt = const Value.absent(),
    this.doneAt = const Value.absent(),
  });
  OutboxCompanion.insert({
    this.seq = const Value.absent(),
    required String userId,
    required String kind,
    required String refId,
    this.path = const Value.absent(),
    this.body = const Value.absent(),
    this.filePath = const Value.absent(),
    this.needsSha = const Value.absent(),
    this.label = const Value.absent(),
    this.status = const Value.absent(),
    this.attempts = const Value.absent(),
    this.nextAttemptAt = const Value.absent(),
    this.lastError = const Value.absent(),
    this.resultJson = const Value.absent(),
    required DateTime createdAt,
    this.doneAt = const Value.absent(),
  }) : userId = Value(userId),
       kind = Value(kind),
       refId = Value(refId),
       createdAt = Value(createdAt);
  static Insertable<OutboxItem> custom({
    Expression<int>? seq,
    Expression<String>? userId,
    Expression<String>? kind,
    Expression<String>? refId,
    Expression<String>? path,
    Expression<String>? body,
    Expression<String>? filePath,
    Expression<String>? needsSha,
    Expression<String>? label,
    Expression<String>? status,
    Expression<int>? attempts,
    Expression<DateTime>? nextAttemptAt,
    Expression<String>? lastError,
    Expression<String>? resultJson,
    Expression<DateTime>? createdAt,
    Expression<DateTime>? doneAt,
  }) {
    return RawValuesInsertable({
      if (seq != null) 'seq': seq,
      if (userId != null) 'user_id': userId,
      if (kind != null) 'kind': kind,
      if (refId != null) 'ref_id': refId,
      if (path != null) 'path': path,
      if (body != null) 'body': body,
      if (filePath != null) 'file_path': filePath,
      if (needsSha != null) 'needs_sha': needsSha,
      if (label != null) 'label': label,
      if (status != null) 'status': status,
      if (attempts != null) 'attempts': attempts,
      if (nextAttemptAt != null) 'next_attempt_at': nextAttemptAt,
      if (lastError != null) 'last_error': lastError,
      if (resultJson != null) 'result_json': resultJson,
      if (createdAt != null) 'created_at': createdAt,
      if (doneAt != null) 'done_at': doneAt,
    });
  }

  OutboxCompanion copyWith({
    Value<int>? seq,
    Value<String>? userId,
    Value<String>? kind,
    Value<String>? refId,
    Value<String?>? path,
    Value<String?>? body,
    Value<String?>? filePath,
    Value<String?>? needsSha,
    Value<String>? label,
    Value<String>? status,
    Value<int>? attempts,
    Value<DateTime?>? nextAttemptAt,
    Value<String?>? lastError,
    Value<String?>? resultJson,
    Value<DateTime>? createdAt,
    Value<DateTime?>? doneAt,
  }) {
    return OutboxCompanion(
      seq: seq ?? this.seq,
      userId: userId ?? this.userId,
      kind: kind ?? this.kind,
      refId: refId ?? this.refId,
      path: path ?? this.path,
      body: body ?? this.body,
      filePath: filePath ?? this.filePath,
      needsSha: needsSha ?? this.needsSha,
      label: label ?? this.label,
      status: status ?? this.status,
      attempts: attempts ?? this.attempts,
      nextAttemptAt: nextAttemptAt ?? this.nextAttemptAt,
      lastError: lastError ?? this.lastError,
      resultJson: resultJson ?? this.resultJson,
      createdAt: createdAt ?? this.createdAt,
      doneAt: doneAt ?? this.doneAt,
    );
  }

  @override
  Map<String, Expression> toColumns(bool nullToAbsent) {
    final map = <String, Expression>{};
    if (seq.present) {
      map['seq'] = Variable<int>(seq.value);
    }
    if (userId.present) {
      map['user_id'] = Variable<String>(userId.value);
    }
    if (kind.present) {
      map['kind'] = Variable<String>(kind.value);
    }
    if (refId.present) {
      map['ref_id'] = Variable<String>(refId.value);
    }
    if (path.present) {
      map['path'] = Variable<String>(path.value);
    }
    if (body.present) {
      map['body'] = Variable<String>(body.value);
    }
    if (filePath.present) {
      map['file_path'] = Variable<String>(filePath.value);
    }
    if (needsSha.present) {
      map['needs_sha'] = Variable<String>(needsSha.value);
    }
    if (label.present) {
      map['label'] = Variable<String>(label.value);
    }
    if (status.present) {
      map['status'] = Variable<String>(status.value);
    }
    if (attempts.present) {
      map['attempts'] = Variable<int>(attempts.value);
    }
    if (nextAttemptAt.present) {
      map['next_attempt_at'] = Variable<DateTime>(nextAttemptAt.value);
    }
    if (lastError.present) {
      map['last_error'] = Variable<String>(lastError.value);
    }
    if (resultJson.present) {
      map['result_json'] = Variable<String>(resultJson.value);
    }
    if (createdAt.present) {
      map['created_at'] = Variable<DateTime>(createdAt.value);
    }
    if (doneAt.present) {
      map['done_at'] = Variable<DateTime>(doneAt.value);
    }
    return map;
  }

  @override
  String toString() {
    return (StringBuffer('OutboxCompanion(')
          ..write('seq: $seq, ')
          ..write('userId: $userId, ')
          ..write('kind: $kind, ')
          ..write('refId: $refId, ')
          ..write('path: $path, ')
          ..write('body: $body, ')
          ..write('filePath: $filePath, ')
          ..write('needsSha: $needsSha, ')
          ..write('label: $label, ')
          ..write('status: $status, ')
          ..write('attempts: $attempts, ')
          ..write('nextAttemptAt: $nextAttemptAt, ')
          ..write('lastError: $lastError, ')
          ..write('resultJson: $resultJson, ')
          ..write('createdAt: $createdAt, ')
          ..write('doneAt: $doneAt')
          ..write(')'))
        .toString();
  }
}

abstract class _$AppDatabase extends GeneratedDatabase {
  _$AppDatabase(QueryExecutor e) : super(e);
  $AppDatabaseManager get managers => $AppDatabaseManager(this);
  late final $KvEntriesTable kvEntries = $KvEntriesTable(this);
  late final $TasksTable tasks = $TasksTable(this);
  late final $TaskPointsTable taskPoints = $TaskPointsTable(this);
  late final $PointGroupsTable pointGroups = $PointGroupsTable(this);
  late final $InstrumentsTable instruments = $InstrumentsTable(this);
  late final $DetectionsTable detections = $DetectionsTable(this);
  late final $OutboxTable outbox = $OutboxTable(this);
  late final Index idxPointsTaskSeq = Index(
    'idx_points_task_seq',
    'CREATE INDEX idx_points_task_seq ON task_points (task_id, seq)',
  );
  late final Index idxDetectionsPoint = Index(
    'idx_detections_point',
    'CREATE INDEX idx_detections_point ON detections (point_id, created_at)',
  );
  late final Index idxOutboxStatus = Index(
    'idx_outbox_status',
    'CREATE INDEX idx_outbox_status ON outbox (user_id, status, seq)',
  );
  @override
  Iterable<TableInfo<Table, Object?>> get allTables =>
      allSchemaEntities.whereType<TableInfo<Table, Object?>>();
  @override
  List<DatabaseSchemaEntity> get allSchemaEntities => [
    kvEntries,
    tasks,
    taskPoints,
    pointGroups,
    instruments,
    detections,
    outbox,
    idxPointsTaskSeq,
    idxDetectionsPoint,
    idxOutboxStatus,
  ];
}

typedef $$KvEntriesTableCreateCompanionBuilder =
    KvEntriesCompanion Function({
      required String key,
      required String value,
      Value<int> rowid,
    });
typedef $$KvEntriesTableUpdateCompanionBuilder =
    KvEntriesCompanion Function({
      Value<String> key,
      Value<String> value,
      Value<int> rowid,
    });

class $$KvEntriesTableFilterComposer
    extends Composer<_$AppDatabase, $KvEntriesTable> {
  $$KvEntriesTableFilterComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnFilters<String> get key => $composableBuilder(
    column: $table.key,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get value => $composableBuilder(
    column: $table.value,
    builder: (column) => ColumnFilters(column),
  );
}

class $$KvEntriesTableOrderingComposer
    extends Composer<_$AppDatabase, $KvEntriesTable> {
  $$KvEntriesTableOrderingComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnOrderings<String> get key => $composableBuilder(
    column: $table.key,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get value => $composableBuilder(
    column: $table.value,
    builder: (column) => ColumnOrderings(column),
  );
}

class $$KvEntriesTableAnnotationComposer
    extends Composer<_$AppDatabase, $KvEntriesTable> {
  $$KvEntriesTableAnnotationComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  GeneratedColumn<String> get key =>
      $composableBuilder(column: $table.key, builder: (column) => column);

  GeneratedColumn<String> get value =>
      $composableBuilder(column: $table.value, builder: (column) => column);
}

class $$KvEntriesTableTableManager
    extends
        RootTableManager<
          _$AppDatabase,
          $KvEntriesTable,
          KvEntry,
          $$KvEntriesTableFilterComposer,
          $$KvEntriesTableOrderingComposer,
          $$KvEntriesTableAnnotationComposer,
          $$KvEntriesTableCreateCompanionBuilder,
          $$KvEntriesTableUpdateCompanionBuilder,
          (KvEntry, BaseReferences<_$AppDatabase, $KvEntriesTable, KvEntry>),
          KvEntry,
          PrefetchHooks Function()
        > {
  $$KvEntriesTableTableManager(_$AppDatabase db, $KvEntriesTable table)
    : super(
        TableManagerState(
          db: db,
          table: table,
          createFilteringComposer: () =>
              $$KvEntriesTableFilterComposer($db: db, $table: table),
          createOrderingComposer: () =>
              $$KvEntriesTableOrderingComposer($db: db, $table: table),
          createComputedFieldComposer: () =>
              $$KvEntriesTableAnnotationComposer($db: db, $table: table),
          updateCompanionCallback:
              ({
                Value<String> key = const Value.absent(),
                Value<String> value = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => KvEntriesCompanion(key: key, value: value, rowid: rowid),
          createCompanionCallback:
              ({
                required String key,
                required String value,
                Value<int> rowid = const Value.absent(),
              }) => KvEntriesCompanion.insert(
                key: key,
                value: value,
                rowid: rowid,
              ),
          withReferenceMapper: (p0) => p0
              .map((e) => (e.readTable(table), BaseReferences(db, table, e)))
              .toList(),
          prefetchHooksCallback: null,
        ),
      );
}

typedef $$KvEntriesTableProcessedTableManager =
    ProcessedTableManager<
      _$AppDatabase,
      $KvEntriesTable,
      KvEntry,
      $$KvEntriesTableFilterComposer,
      $$KvEntriesTableOrderingComposer,
      $$KvEntriesTableAnnotationComposer,
      $$KvEntriesTableCreateCompanionBuilder,
      $$KvEntriesTableUpdateCompanionBuilder,
      (KvEntry, BaseReferences<_$AppDatabase, $KvEntriesTable, KvEntry>),
      KvEntry,
      PrefetchHooks Function()
    >;
typedef $$TasksTableCreateCompanionBuilder =
    TasksCompanion Function({
      required String id,
      required String userId,
      Value<String> enterpriseId,
      Value<String> enterprise,
      Value<String?> unitId,
      Value<String> unit,
      Value<String> plan,
      required String name,
      Value<String> kind,
      Value<String?> dueOn,
      Value<int> pointCount,
      Value<int> doneCount,
      Value<bool> onServer,
      Value<String?> extraJson,
      Value<DateTime?> downloadedAt,
      Value<String?> serverTime,
      Value<int> rowid,
    });
typedef $$TasksTableUpdateCompanionBuilder =
    TasksCompanion Function({
      Value<String> id,
      Value<String> userId,
      Value<String> enterpriseId,
      Value<String> enterprise,
      Value<String?> unitId,
      Value<String> unit,
      Value<String> plan,
      Value<String> name,
      Value<String> kind,
      Value<String?> dueOn,
      Value<int> pointCount,
      Value<int> doneCount,
      Value<bool> onServer,
      Value<String?> extraJson,
      Value<DateTime?> downloadedAt,
      Value<String?> serverTime,
      Value<int> rowid,
    });

class $$TasksTableFilterComposer extends Composer<_$AppDatabase, $TasksTable> {
  $$TasksTableFilterComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnFilters<String> get id => $composableBuilder(
    column: $table.id,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get userId => $composableBuilder(
    column: $table.userId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get enterpriseId => $composableBuilder(
    column: $table.enterpriseId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get enterprise => $composableBuilder(
    column: $table.enterprise,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get unitId => $composableBuilder(
    column: $table.unitId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get unit => $composableBuilder(
    column: $table.unit,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get plan => $composableBuilder(
    column: $table.plan,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get name => $composableBuilder(
    column: $table.name,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get kind => $composableBuilder(
    column: $table.kind,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get dueOn => $composableBuilder(
    column: $table.dueOn,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<int> get pointCount => $composableBuilder(
    column: $table.pointCount,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<int> get doneCount => $composableBuilder(
    column: $table.doneCount,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<bool> get onServer => $composableBuilder(
    column: $table.onServer,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get extraJson => $composableBuilder(
    column: $table.extraJson,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<DateTime> get downloadedAt => $composableBuilder(
    column: $table.downloadedAt,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get serverTime => $composableBuilder(
    column: $table.serverTime,
    builder: (column) => ColumnFilters(column),
  );
}

class $$TasksTableOrderingComposer
    extends Composer<_$AppDatabase, $TasksTable> {
  $$TasksTableOrderingComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnOrderings<String> get id => $composableBuilder(
    column: $table.id,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get userId => $composableBuilder(
    column: $table.userId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get enterpriseId => $composableBuilder(
    column: $table.enterpriseId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get enterprise => $composableBuilder(
    column: $table.enterprise,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get unitId => $composableBuilder(
    column: $table.unitId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get unit => $composableBuilder(
    column: $table.unit,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get plan => $composableBuilder(
    column: $table.plan,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get name => $composableBuilder(
    column: $table.name,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get kind => $composableBuilder(
    column: $table.kind,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get dueOn => $composableBuilder(
    column: $table.dueOn,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<int> get pointCount => $composableBuilder(
    column: $table.pointCount,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<int> get doneCount => $composableBuilder(
    column: $table.doneCount,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<bool> get onServer => $composableBuilder(
    column: $table.onServer,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get extraJson => $composableBuilder(
    column: $table.extraJson,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<DateTime> get downloadedAt => $composableBuilder(
    column: $table.downloadedAt,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get serverTime => $composableBuilder(
    column: $table.serverTime,
    builder: (column) => ColumnOrderings(column),
  );
}

class $$TasksTableAnnotationComposer
    extends Composer<_$AppDatabase, $TasksTable> {
  $$TasksTableAnnotationComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  GeneratedColumn<String> get id =>
      $composableBuilder(column: $table.id, builder: (column) => column);

  GeneratedColumn<String> get userId =>
      $composableBuilder(column: $table.userId, builder: (column) => column);

  GeneratedColumn<String> get enterpriseId => $composableBuilder(
    column: $table.enterpriseId,
    builder: (column) => column,
  );

  GeneratedColumn<String> get enterprise => $composableBuilder(
    column: $table.enterprise,
    builder: (column) => column,
  );

  GeneratedColumn<String> get unitId =>
      $composableBuilder(column: $table.unitId, builder: (column) => column);

  GeneratedColumn<String> get unit =>
      $composableBuilder(column: $table.unit, builder: (column) => column);

  GeneratedColumn<String> get plan =>
      $composableBuilder(column: $table.plan, builder: (column) => column);

  GeneratedColumn<String> get name =>
      $composableBuilder(column: $table.name, builder: (column) => column);

  GeneratedColumn<String> get kind =>
      $composableBuilder(column: $table.kind, builder: (column) => column);

  GeneratedColumn<String> get dueOn =>
      $composableBuilder(column: $table.dueOn, builder: (column) => column);

  GeneratedColumn<int> get pointCount => $composableBuilder(
    column: $table.pointCount,
    builder: (column) => column,
  );

  GeneratedColumn<int> get doneCount =>
      $composableBuilder(column: $table.doneCount, builder: (column) => column);

  GeneratedColumn<bool> get onServer =>
      $composableBuilder(column: $table.onServer, builder: (column) => column);

  GeneratedColumn<String> get extraJson =>
      $composableBuilder(column: $table.extraJson, builder: (column) => column);

  GeneratedColumn<DateTime> get downloadedAt => $composableBuilder(
    column: $table.downloadedAt,
    builder: (column) => column,
  );

  GeneratedColumn<String> get serverTime => $composableBuilder(
    column: $table.serverTime,
    builder: (column) => column,
  );
}

class $$TasksTableTableManager
    extends
        RootTableManager<
          _$AppDatabase,
          $TasksTable,
          TaskRow,
          $$TasksTableFilterComposer,
          $$TasksTableOrderingComposer,
          $$TasksTableAnnotationComposer,
          $$TasksTableCreateCompanionBuilder,
          $$TasksTableUpdateCompanionBuilder,
          (TaskRow, BaseReferences<_$AppDatabase, $TasksTable, TaskRow>),
          TaskRow,
          PrefetchHooks Function()
        > {
  $$TasksTableTableManager(_$AppDatabase db, $TasksTable table)
    : super(
        TableManagerState(
          db: db,
          table: table,
          createFilteringComposer: () =>
              $$TasksTableFilterComposer($db: db, $table: table),
          createOrderingComposer: () =>
              $$TasksTableOrderingComposer($db: db, $table: table),
          createComputedFieldComposer: () =>
              $$TasksTableAnnotationComposer($db: db, $table: table),
          updateCompanionCallback:
              ({
                Value<String> id = const Value.absent(),
                Value<String> userId = const Value.absent(),
                Value<String> enterpriseId = const Value.absent(),
                Value<String> enterprise = const Value.absent(),
                Value<String?> unitId = const Value.absent(),
                Value<String> unit = const Value.absent(),
                Value<String> plan = const Value.absent(),
                Value<String> name = const Value.absent(),
                Value<String> kind = const Value.absent(),
                Value<String?> dueOn = const Value.absent(),
                Value<int> pointCount = const Value.absent(),
                Value<int> doneCount = const Value.absent(),
                Value<bool> onServer = const Value.absent(),
                Value<String?> extraJson = const Value.absent(),
                Value<DateTime?> downloadedAt = const Value.absent(),
                Value<String?> serverTime = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => TasksCompanion(
                id: id,
                userId: userId,
                enterpriseId: enterpriseId,
                enterprise: enterprise,
                unitId: unitId,
                unit: unit,
                plan: plan,
                name: name,
                kind: kind,
                dueOn: dueOn,
                pointCount: pointCount,
                doneCount: doneCount,
                onServer: onServer,
                extraJson: extraJson,
                downloadedAt: downloadedAt,
                serverTime: serverTime,
                rowid: rowid,
              ),
          createCompanionCallback:
              ({
                required String id,
                required String userId,
                Value<String> enterpriseId = const Value.absent(),
                Value<String> enterprise = const Value.absent(),
                Value<String?> unitId = const Value.absent(),
                Value<String> unit = const Value.absent(),
                Value<String> plan = const Value.absent(),
                required String name,
                Value<String> kind = const Value.absent(),
                Value<String?> dueOn = const Value.absent(),
                Value<int> pointCount = const Value.absent(),
                Value<int> doneCount = const Value.absent(),
                Value<bool> onServer = const Value.absent(),
                Value<String?> extraJson = const Value.absent(),
                Value<DateTime?> downloadedAt = const Value.absent(),
                Value<String?> serverTime = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => TasksCompanion.insert(
                id: id,
                userId: userId,
                enterpriseId: enterpriseId,
                enterprise: enterprise,
                unitId: unitId,
                unit: unit,
                plan: plan,
                name: name,
                kind: kind,
                dueOn: dueOn,
                pointCount: pointCount,
                doneCount: doneCount,
                onServer: onServer,
                extraJson: extraJson,
                downloadedAt: downloadedAt,
                serverTime: serverTime,
                rowid: rowid,
              ),
          withReferenceMapper: (p0) => p0
              .map((e) => (e.readTable(table), BaseReferences(db, table, e)))
              .toList(),
          prefetchHooksCallback: null,
        ),
      );
}

typedef $$TasksTableProcessedTableManager =
    ProcessedTableManager<
      _$AppDatabase,
      $TasksTable,
      TaskRow,
      $$TasksTableFilterComposer,
      $$TasksTableOrderingComposer,
      $$TasksTableAnnotationComposer,
      $$TasksTableCreateCompanionBuilder,
      $$TasksTableUpdateCompanionBuilder,
      (TaskRow, BaseReferences<_$AppDatabase, $TasksTable, TaskRow>),
      TaskRow,
      PrefetchHooks Function()
    >;
typedef $$TaskPointsTableCreateCompanionBuilder =
    TaskPointsCompanion Function({
      required String taskId,
      required String pointId,
      required int seq,
      required String code,
      Value<String> component,
      Value<String> medium,
      Value<bool> accessible,
      Value<bool> done,
      Value<String?> groupId,
      Value<String?> groupCode,
      Value<String?> tagNo,
      Value<double?> sizeMm,
      Value<String?> material,
      Value<String?> photoId,
      Value<double?> x,
      Value<double?> y,
      Value<double?> threshold,
      Value<String?> thresholdRef,
      Value<String?> lastJson,
      Value<int> rowid,
    });
typedef $$TaskPointsTableUpdateCompanionBuilder =
    TaskPointsCompanion Function({
      Value<String> taskId,
      Value<String> pointId,
      Value<int> seq,
      Value<String> code,
      Value<String> component,
      Value<String> medium,
      Value<bool> accessible,
      Value<bool> done,
      Value<String?> groupId,
      Value<String?> groupCode,
      Value<String?> tagNo,
      Value<double?> sizeMm,
      Value<String?> material,
      Value<String?> photoId,
      Value<double?> x,
      Value<double?> y,
      Value<double?> threshold,
      Value<String?> thresholdRef,
      Value<String?> lastJson,
      Value<int> rowid,
    });

class $$TaskPointsTableFilterComposer
    extends Composer<_$AppDatabase, $TaskPointsTable> {
  $$TaskPointsTableFilterComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnFilters<String> get taskId => $composableBuilder(
    column: $table.taskId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get pointId => $composableBuilder(
    column: $table.pointId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<int> get seq => $composableBuilder(
    column: $table.seq,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get code => $composableBuilder(
    column: $table.code,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get component => $composableBuilder(
    column: $table.component,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get medium => $composableBuilder(
    column: $table.medium,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<bool> get accessible => $composableBuilder(
    column: $table.accessible,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<bool> get done => $composableBuilder(
    column: $table.done,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get groupId => $composableBuilder(
    column: $table.groupId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get groupCode => $composableBuilder(
    column: $table.groupCode,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get tagNo => $composableBuilder(
    column: $table.tagNo,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<double> get sizeMm => $composableBuilder(
    column: $table.sizeMm,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get material => $composableBuilder(
    column: $table.material,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get photoId => $composableBuilder(
    column: $table.photoId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<double> get x => $composableBuilder(
    column: $table.x,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<double> get y => $composableBuilder(
    column: $table.y,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<double> get threshold => $composableBuilder(
    column: $table.threshold,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get thresholdRef => $composableBuilder(
    column: $table.thresholdRef,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get lastJson => $composableBuilder(
    column: $table.lastJson,
    builder: (column) => ColumnFilters(column),
  );
}

class $$TaskPointsTableOrderingComposer
    extends Composer<_$AppDatabase, $TaskPointsTable> {
  $$TaskPointsTableOrderingComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnOrderings<String> get taskId => $composableBuilder(
    column: $table.taskId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get pointId => $composableBuilder(
    column: $table.pointId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<int> get seq => $composableBuilder(
    column: $table.seq,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get code => $composableBuilder(
    column: $table.code,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get component => $composableBuilder(
    column: $table.component,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get medium => $composableBuilder(
    column: $table.medium,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<bool> get accessible => $composableBuilder(
    column: $table.accessible,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<bool> get done => $composableBuilder(
    column: $table.done,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get groupId => $composableBuilder(
    column: $table.groupId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get groupCode => $composableBuilder(
    column: $table.groupCode,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get tagNo => $composableBuilder(
    column: $table.tagNo,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<double> get sizeMm => $composableBuilder(
    column: $table.sizeMm,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get material => $composableBuilder(
    column: $table.material,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get photoId => $composableBuilder(
    column: $table.photoId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<double> get x => $composableBuilder(
    column: $table.x,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<double> get y => $composableBuilder(
    column: $table.y,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<double> get threshold => $composableBuilder(
    column: $table.threshold,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get thresholdRef => $composableBuilder(
    column: $table.thresholdRef,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get lastJson => $composableBuilder(
    column: $table.lastJson,
    builder: (column) => ColumnOrderings(column),
  );
}

class $$TaskPointsTableAnnotationComposer
    extends Composer<_$AppDatabase, $TaskPointsTable> {
  $$TaskPointsTableAnnotationComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  GeneratedColumn<String> get taskId =>
      $composableBuilder(column: $table.taskId, builder: (column) => column);

  GeneratedColumn<String> get pointId =>
      $composableBuilder(column: $table.pointId, builder: (column) => column);

  GeneratedColumn<int> get seq =>
      $composableBuilder(column: $table.seq, builder: (column) => column);

  GeneratedColumn<String> get code =>
      $composableBuilder(column: $table.code, builder: (column) => column);

  GeneratedColumn<String> get component =>
      $composableBuilder(column: $table.component, builder: (column) => column);

  GeneratedColumn<String> get medium =>
      $composableBuilder(column: $table.medium, builder: (column) => column);

  GeneratedColumn<bool> get accessible => $composableBuilder(
    column: $table.accessible,
    builder: (column) => column,
  );

  GeneratedColumn<bool> get done =>
      $composableBuilder(column: $table.done, builder: (column) => column);

  GeneratedColumn<String> get groupId =>
      $composableBuilder(column: $table.groupId, builder: (column) => column);

  GeneratedColumn<String> get groupCode =>
      $composableBuilder(column: $table.groupCode, builder: (column) => column);

  GeneratedColumn<String> get tagNo =>
      $composableBuilder(column: $table.tagNo, builder: (column) => column);

  GeneratedColumn<double> get sizeMm =>
      $composableBuilder(column: $table.sizeMm, builder: (column) => column);

  GeneratedColumn<String> get material =>
      $composableBuilder(column: $table.material, builder: (column) => column);

  GeneratedColumn<String> get photoId =>
      $composableBuilder(column: $table.photoId, builder: (column) => column);

  GeneratedColumn<double> get x =>
      $composableBuilder(column: $table.x, builder: (column) => column);

  GeneratedColumn<double> get y =>
      $composableBuilder(column: $table.y, builder: (column) => column);

  GeneratedColumn<double> get threshold =>
      $composableBuilder(column: $table.threshold, builder: (column) => column);

  GeneratedColumn<String> get thresholdRef => $composableBuilder(
    column: $table.thresholdRef,
    builder: (column) => column,
  );

  GeneratedColumn<String> get lastJson =>
      $composableBuilder(column: $table.lastJson, builder: (column) => column);
}

class $$TaskPointsTableTableManager
    extends
        RootTableManager<
          _$AppDatabase,
          $TaskPointsTable,
          PointRow,
          $$TaskPointsTableFilterComposer,
          $$TaskPointsTableOrderingComposer,
          $$TaskPointsTableAnnotationComposer,
          $$TaskPointsTableCreateCompanionBuilder,
          $$TaskPointsTableUpdateCompanionBuilder,
          (PointRow, BaseReferences<_$AppDatabase, $TaskPointsTable, PointRow>),
          PointRow,
          PrefetchHooks Function()
        > {
  $$TaskPointsTableTableManager(_$AppDatabase db, $TaskPointsTable table)
    : super(
        TableManagerState(
          db: db,
          table: table,
          createFilteringComposer: () =>
              $$TaskPointsTableFilterComposer($db: db, $table: table),
          createOrderingComposer: () =>
              $$TaskPointsTableOrderingComposer($db: db, $table: table),
          createComputedFieldComposer: () =>
              $$TaskPointsTableAnnotationComposer($db: db, $table: table),
          updateCompanionCallback:
              ({
                Value<String> taskId = const Value.absent(),
                Value<String> pointId = const Value.absent(),
                Value<int> seq = const Value.absent(),
                Value<String> code = const Value.absent(),
                Value<String> component = const Value.absent(),
                Value<String> medium = const Value.absent(),
                Value<bool> accessible = const Value.absent(),
                Value<bool> done = const Value.absent(),
                Value<String?> groupId = const Value.absent(),
                Value<String?> groupCode = const Value.absent(),
                Value<String?> tagNo = const Value.absent(),
                Value<double?> sizeMm = const Value.absent(),
                Value<String?> material = const Value.absent(),
                Value<String?> photoId = const Value.absent(),
                Value<double?> x = const Value.absent(),
                Value<double?> y = const Value.absent(),
                Value<double?> threshold = const Value.absent(),
                Value<String?> thresholdRef = const Value.absent(),
                Value<String?> lastJson = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => TaskPointsCompanion(
                taskId: taskId,
                pointId: pointId,
                seq: seq,
                code: code,
                component: component,
                medium: medium,
                accessible: accessible,
                done: done,
                groupId: groupId,
                groupCode: groupCode,
                tagNo: tagNo,
                sizeMm: sizeMm,
                material: material,
                photoId: photoId,
                x: x,
                y: y,
                threshold: threshold,
                thresholdRef: thresholdRef,
                lastJson: lastJson,
                rowid: rowid,
              ),
          createCompanionCallback:
              ({
                required String taskId,
                required String pointId,
                required int seq,
                required String code,
                Value<String> component = const Value.absent(),
                Value<String> medium = const Value.absent(),
                Value<bool> accessible = const Value.absent(),
                Value<bool> done = const Value.absent(),
                Value<String?> groupId = const Value.absent(),
                Value<String?> groupCode = const Value.absent(),
                Value<String?> tagNo = const Value.absent(),
                Value<double?> sizeMm = const Value.absent(),
                Value<String?> material = const Value.absent(),
                Value<String?> photoId = const Value.absent(),
                Value<double?> x = const Value.absent(),
                Value<double?> y = const Value.absent(),
                Value<double?> threshold = const Value.absent(),
                Value<String?> thresholdRef = const Value.absent(),
                Value<String?> lastJson = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => TaskPointsCompanion.insert(
                taskId: taskId,
                pointId: pointId,
                seq: seq,
                code: code,
                component: component,
                medium: medium,
                accessible: accessible,
                done: done,
                groupId: groupId,
                groupCode: groupCode,
                tagNo: tagNo,
                sizeMm: sizeMm,
                material: material,
                photoId: photoId,
                x: x,
                y: y,
                threshold: threshold,
                thresholdRef: thresholdRef,
                lastJson: lastJson,
                rowid: rowid,
              ),
          withReferenceMapper: (p0) => p0
              .map((e) => (e.readTable(table), BaseReferences(db, table, e)))
              .toList(),
          prefetchHooksCallback: null,
        ),
      );
}

typedef $$TaskPointsTableProcessedTableManager =
    ProcessedTableManager<
      _$AppDatabase,
      $TaskPointsTable,
      PointRow,
      $$TaskPointsTableFilterComposer,
      $$TaskPointsTableOrderingComposer,
      $$TaskPointsTableAnnotationComposer,
      $$TaskPointsTableCreateCompanionBuilder,
      $$TaskPointsTableUpdateCompanionBuilder,
      (PointRow, BaseReferences<_$AppDatabase, $TaskPointsTable, PointRow>),
      PointRow,
      PrefetchHooks Function()
    >;
typedef $$PointGroupsTableCreateCompanionBuilder =
    PointGroupsCompanion Function({
      required String id,
      required String code,
      Value<String?> tagNo,
      Value<String?> location,
      Value<String?> photoId,
      Value<String?> photoSha,
      Value<int?> photoVersion,
      Value<int?> width,
      Value<int?> height,
      Value<int> rowid,
    });
typedef $$PointGroupsTableUpdateCompanionBuilder =
    PointGroupsCompanion Function({
      Value<String> id,
      Value<String> code,
      Value<String?> tagNo,
      Value<String?> location,
      Value<String?> photoId,
      Value<String?> photoSha,
      Value<int?> photoVersion,
      Value<int?> width,
      Value<int?> height,
      Value<int> rowid,
    });

class $$PointGroupsTableFilterComposer
    extends Composer<_$AppDatabase, $PointGroupsTable> {
  $$PointGroupsTableFilterComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnFilters<String> get id => $composableBuilder(
    column: $table.id,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get code => $composableBuilder(
    column: $table.code,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get tagNo => $composableBuilder(
    column: $table.tagNo,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get location => $composableBuilder(
    column: $table.location,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get photoId => $composableBuilder(
    column: $table.photoId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get photoSha => $composableBuilder(
    column: $table.photoSha,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<int> get photoVersion => $composableBuilder(
    column: $table.photoVersion,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<int> get width => $composableBuilder(
    column: $table.width,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<int> get height => $composableBuilder(
    column: $table.height,
    builder: (column) => ColumnFilters(column),
  );
}

class $$PointGroupsTableOrderingComposer
    extends Composer<_$AppDatabase, $PointGroupsTable> {
  $$PointGroupsTableOrderingComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnOrderings<String> get id => $composableBuilder(
    column: $table.id,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get code => $composableBuilder(
    column: $table.code,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get tagNo => $composableBuilder(
    column: $table.tagNo,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get location => $composableBuilder(
    column: $table.location,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get photoId => $composableBuilder(
    column: $table.photoId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get photoSha => $composableBuilder(
    column: $table.photoSha,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<int> get photoVersion => $composableBuilder(
    column: $table.photoVersion,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<int> get width => $composableBuilder(
    column: $table.width,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<int> get height => $composableBuilder(
    column: $table.height,
    builder: (column) => ColumnOrderings(column),
  );
}

class $$PointGroupsTableAnnotationComposer
    extends Composer<_$AppDatabase, $PointGroupsTable> {
  $$PointGroupsTableAnnotationComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  GeneratedColumn<String> get id =>
      $composableBuilder(column: $table.id, builder: (column) => column);

  GeneratedColumn<String> get code =>
      $composableBuilder(column: $table.code, builder: (column) => column);

  GeneratedColumn<String> get tagNo =>
      $composableBuilder(column: $table.tagNo, builder: (column) => column);

  GeneratedColumn<String> get location =>
      $composableBuilder(column: $table.location, builder: (column) => column);

  GeneratedColumn<String> get photoId =>
      $composableBuilder(column: $table.photoId, builder: (column) => column);

  GeneratedColumn<String> get photoSha =>
      $composableBuilder(column: $table.photoSha, builder: (column) => column);

  GeneratedColumn<int> get photoVersion => $composableBuilder(
    column: $table.photoVersion,
    builder: (column) => column,
  );

  GeneratedColumn<int> get width =>
      $composableBuilder(column: $table.width, builder: (column) => column);

  GeneratedColumn<int> get height =>
      $composableBuilder(column: $table.height, builder: (column) => column);
}

class $$PointGroupsTableTableManager
    extends
        RootTableManager<
          _$AppDatabase,
          $PointGroupsTable,
          GroupRow,
          $$PointGroupsTableFilterComposer,
          $$PointGroupsTableOrderingComposer,
          $$PointGroupsTableAnnotationComposer,
          $$PointGroupsTableCreateCompanionBuilder,
          $$PointGroupsTableUpdateCompanionBuilder,
          (
            GroupRow,
            BaseReferences<_$AppDatabase, $PointGroupsTable, GroupRow>,
          ),
          GroupRow,
          PrefetchHooks Function()
        > {
  $$PointGroupsTableTableManager(_$AppDatabase db, $PointGroupsTable table)
    : super(
        TableManagerState(
          db: db,
          table: table,
          createFilteringComposer: () =>
              $$PointGroupsTableFilterComposer($db: db, $table: table),
          createOrderingComposer: () =>
              $$PointGroupsTableOrderingComposer($db: db, $table: table),
          createComputedFieldComposer: () =>
              $$PointGroupsTableAnnotationComposer($db: db, $table: table),
          updateCompanionCallback:
              ({
                Value<String> id = const Value.absent(),
                Value<String> code = const Value.absent(),
                Value<String?> tagNo = const Value.absent(),
                Value<String?> location = const Value.absent(),
                Value<String?> photoId = const Value.absent(),
                Value<String?> photoSha = const Value.absent(),
                Value<int?> photoVersion = const Value.absent(),
                Value<int?> width = const Value.absent(),
                Value<int?> height = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => PointGroupsCompanion(
                id: id,
                code: code,
                tagNo: tagNo,
                location: location,
                photoId: photoId,
                photoSha: photoSha,
                photoVersion: photoVersion,
                width: width,
                height: height,
                rowid: rowid,
              ),
          createCompanionCallback:
              ({
                required String id,
                required String code,
                Value<String?> tagNo = const Value.absent(),
                Value<String?> location = const Value.absent(),
                Value<String?> photoId = const Value.absent(),
                Value<String?> photoSha = const Value.absent(),
                Value<int?> photoVersion = const Value.absent(),
                Value<int?> width = const Value.absent(),
                Value<int?> height = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => PointGroupsCompanion.insert(
                id: id,
                code: code,
                tagNo: tagNo,
                location: location,
                photoId: photoId,
                photoSha: photoSha,
                photoVersion: photoVersion,
                width: width,
                height: height,
                rowid: rowid,
              ),
          withReferenceMapper: (p0) => p0
              .map((e) => (e.readTable(table), BaseReferences(db, table, e)))
              .toList(),
          prefetchHooksCallback: null,
        ),
      );
}

typedef $$PointGroupsTableProcessedTableManager =
    ProcessedTableManager<
      _$AppDatabase,
      $PointGroupsTable,
      GroupRow,
      $$PointGroupsTableFilterComposer,
      $$PointGroupsTableOrderingComposer,
      $$PointGroupsTableAnnotationComposer,
      $$PointGroupsTableCreateCompanionBuilder,
      $$PointGroupsTableUpdateCompanionBuilder,
      (GroupRow, BaseReferences<_$AppDatabase, $PointGroupsTable, GroupRow>),
      GroupRow,
      PrefetchHooks Function()
    >;
typedef $$InstrumentsTableCreateCompanionBuilder =
    InstrumentsCompanion Function({
      required String id,
      required String model,
      Value<String> serial,
      Value<String> detectorType,
      Value<String> driver,
      Value<String?> calibrationDue,
      Value<int> rowid,
    });
typedef $$InstrumentsTableUpdateCompanionBuilder =
    InstrumentsCompanion Function({
      Value<String> id,
      Value<String> model,
      Value<String> serial,
      Value<String> detectorType,
      Value<String> driver,
      Value<String?> calibrationDue,
      Value<int> rowid,
    });

class $$InstrumentsTableFilterComposer
    extends Composer<_$AppDatabase, $InstrumentsTable> {
  $$InstrumentsTableFilterComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnFilters<String> get id => $composableBuilder(
    column: $table.id,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get model => $composableBuilder(
    column: $table.model,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get serial => $composableBuilder(
    column: $table.serial,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get detectorType => $composableBuilder(
    column: $table.detectorType,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get driver => $composableBuilder(
    column: $table.driver,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get calibrationDue => $composableBuilder(
    column: $table.calibrationDue,
    builder: (column) => ColumnFilters(column),
  );
}

class $$InstrumentsTableOrderingComposer
    extends Composer<_$AppDatabase, $InstrumentsTable> {
  $$InstrumentsTableOrderingComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnOrderings<String> get id => $composableBuilder(
    column: $table.id,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get model => $composableBuilder(
    column: $table.model,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get serial => $composableBuilder(
    column: $table.serial,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get detectorType => $composableBuilder(
    column: $table.detectorType,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get driver => $composableBuilder(
    column: $table.driver,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get calibrationDue => $composableBuilder(
    column: $table.calibrationDue,
    builder: (column) => ColumnOrderings(column),
  );
}

class $$InstrumentsTableAnnotationComposer
    extends Composer<_$AppDatabase, $InstrumentsTable> {
  $$InstrumentsTableAnnotationComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  GeneratedColumn<String> get id =>
      $composableBuilder(column: $table.id, builder: (column) => column);

  GeneratedColumn<String> get model =>
      $composableBuilder(column: $table.model, builder: (column) => column);

  GeneratedColumn<String> get serial =>
      $composableBuilder(column: $table.serial, builder: (column) => column);

  GeneratedColumn<String> get detectorType => $composableBuilder(
    column: $table.detectorType,
    builder: (column) => column,
  );

  GeneratedColumn<String> get driver =>
      $composableBuilder(column: $table.driver, builder: (column) => column);

  GeneratedColumn<String> get calibrationDue => $composableBuilder(
    column: $table.calibrationDue,
    builder: (column) => column,
  );
}

class $$InstrumentsTableTableManager
    extends
        RootTableManager<
          _$AppDatabase,
          $InstrumentsTable,
          InstrumentRow,
          $$InstrumentsTableFilterComposer,
          $$InstrumentsTableOrderingComposer,
          $$InstrumentsTableAnnotationComposer,
          $$InstrumentsTableCreateCompanionBuilder,
          $$InstrumentsTableUpdateCompanionBuilder,
          (
            InstrumentRow,
            BaseReferences<_$AppDatabase, $InstrumentsTable, InstrumentRow>,
          ),
          InstrumentRow,
          PrefetchHooks Function()
        > {
  $$InstrumentsTableTableManager(_$AppDatabase db, $InstrumentsTable table)
    : super(
        TableManagerState(
          db: db,
          table: table,
          createFilteringComposer: () =>
              $$InstrumentsTableFilterComposer($db: db, $table: table),
          createOrderingComposer: () =>
              $$InstrumentsTableOrderingComposer($db: db, $table: table),
          createComputedFieldComposer: () =>
              $$InstrumentsTableAnnotationComposer($db: db, $table: table),
          updateCompanionCallback:
              ({
                Value<String> id = const Value.absent(),
                Value<String> model = const Value.absent(),
                Value<String> serial = const Value.absent(),
                Value<String> detectorType = const Value.absent(),
                Value<String> driver = const Value.absent(),
                Value<String?> calibrationDue = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => InstrumentsCompanion(
                id: id,
                model: model,
                serial: serial,
                detectorType: detectorType,
                driver: driver,
                calibrationDue: calibrationDue,
                rowid: rowid,
              ),
          createCompanionCallback:
              ({
                required String id,
                required String model,
                Value<String> serial = const Value.absent(),
                Value<String> detectorType = const Value.absent(),
                Value<String> driver = const Value.absent(),
                Value<String?> calibrationDue = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => InstrumentsCompanion.insert(
                id: id,
                model: model,
                serial: serial,
                detectorType: detectorType,
                driver: driver,
                calibrationDue: calibrationDue,
                rowid: rowid,
              ),
          withReferenceMapper: (p0) => p0
              .map((e) => (e.readTable(table), BaseReferences(db, table, e)))
              .toList(),
          prefetchHooksCallback: null,
        ),
      );
}

typedef $$InstrumentsTableProcessedTableManager =
    ProcessedTableManager<
      _$AppDatabase,
      $InstrumentsTable,
      InstrumentRow,
      $$InstrumentsTableFilterComposer,
      $$InstrumentsTableOrderingComposer,
      $$InstrumentsTableAnnotationComposer,
      $$InstrumentsTableCreateCompanionBuilder,
      $$InstrumentsTableUpdateCompanionBuilder,
      (
        InstrumentRow,
        BaseReferences<_$AppDatabase, $InstrumentsTable, InstrumentRow>,
      ),
      InstrumentRow,
      PrefetchHooks Function()
    >;
typedef $$DetectionsTableCreateCompanionBuilder =
    DetectionsCompanion Function({
      required String id,
      required String userId,
      Value<String?> taskId,
      required String pointId,
      Value<String> pointCode,
      Value<String?> repairId,
      required String kind,
      required String method,
      required DateTime startedAt,
      required DateTime endedAt,
      Value<String?> instrumentId,
      Value<double?> reading,
      Value<double?> background,
      Value<double> dilution,
      Value<bool> flameout,
      Value<bool?> visualLeak,
      required String sourceLevel,
      Value<String?> rawJson,
      Value<double?> lat,
      Value<double?> lon,
      Value<String?> photoPath,
      Value<String?> photoSha,
      Value<String> note,
      required DateTime createdAt,
      Value<String> status,
      Value<String?> resultJson,
      Value<String?> error,
      Value<int> rowid,
    });
typedef $$DetectionsTableUpdateCompanionBuilder =
    DetectionsCompanion Function({
      Value<String> id,
      Value<String> userId,
      Value<String?> taskId,
      Value<String> pointId,
      Value<String> pointCode,
      Value<String?> repairId,
      Value<String> kind,
      Value<String> method,
      Value<DateTime> startedAt,
      Value<DateTime> endedAt,
      Value<String?> instrumentId,
      Value<double?> reading,
      Value<double?> background,
      Value<double> dilution,
      Value<bool> flameout,
      Value<bool?> visualLeak,
      Value<String> sourceLevel,
      Value<String?> rawJson,
      Value<double?> lat,
      Value<double?> lon,
      Value<String?> photoPath,
      Value<String?> photoSha,
      Value<String> note,
      Value<DateTime> createdAt,
      Value<String> status,
      Value<String?> resultJson,
      Value<String?> error,
      Value<int> rowid,
    });

class $$DetectionsTableFilterComposer
    extends Composer<_$AppDatabase, $DetectionsTable> {
  $$DetectionsTableFilterComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnFilters<String> get id => $composableBuilder(
    column: $table.id,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get userId => $composableBuilder(
    column: $table.userId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get taskId => $composableBuilder(
    column: $table.taskId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get pointId => $composableBuilder(
    column: $table.pointId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get pointCode => $composableBuilder(
    column: $table.pointCode,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get repairId => $composableBuilder(
    column: $table.repairId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get kind => $composableBuilder(
    column: $table.kind,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get method => $composableBuilder(
    column: $table.method,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<DateTime> get startedAt => $composableBuilder(
    column: $table.startedAt,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<DateTime> get endedAt => $composableBuilder(
    column: $table.endedAt,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get instrumentId => $composableBuilder(
    column: $table.instrumentId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<double> get reading => $composableBuilder(
    column: $table.reading,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<double> get background => $composableBuilder(
    column: $table.background,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<double> get dilution => $composableBuilder(
    column: $table.dilution,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<bool> get flameout => $composableBuilder(
    column: $table.flameout,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<bool> get visualLeak => $composableBuilder(
    column: $table.visualLeak,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get sourceLevel => $composableBuilder(
    column: $table.sourceLevel,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get rawJson => $composableBuilder(
    column: $table.rawJson,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<double> get lat => $composableBuilder(
    column: $table.lat,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<double> get lon => $composableBuilder(
    column: $table.lon,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get photoPath => $composableBuilder(
    column: $table.photoPath,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get photoSha => $composableBuilder(
    column: $table.photoSha,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get note => $composableBuilder(
    column: $table.note,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<DateTime> get createdAt => $composableBuilder(
    column: $table.createdAt,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get status => $composableBuilder(
    column: $table.status,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get resultJson => $composableBuilder(
    column: $table.resultJson,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get error => $composableBuilder(
    column: $table.error,
    builder: (column) => ColumnFilters(column),
  );
}

class $$DetectionsTableOrderingComposer
    extends Composer<_$AppDatabase, $DetectionsTable> {
  $$DetectionsTableOrderingComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnOrderings<String> get id => $composableBuilder(
    column: $table.id,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get userId => $composableBuilder(
    column: $table.userId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get taskId => $composableBuilder(
    column: $table.taskId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get pointId => $composableBuilder(
    column: $table.pointId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get pointCode => $composableBuilder(
    column: $table.pointCode,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get repairId => $composableBuilder(
    column: $table.repairId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get kind => $composableBuilder(
    column: $table.kind,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get method => $composableBuilder(
    column: $table.method,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<DateTime> get startedAt => $composableBuilder(
    column: $table.startedAt,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<DateTime> get endedAt => $composableBuilder(
    column: $table.endedAt,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get instrumentId => $composableBuilder(
    column: $table.instrumentId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<double> get reading => $composableBuilder(
    column: $table.reading,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<double> get background => $composableBuilder(
    column: $table.background,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<double> get dilution => $composableBuilder(
    column: $table.dilution,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<bool> get flameout => $composableBuilder(
    column: $table.flameout,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<bool> get visualLeak => $composableBuilder(
    column: $table.visualLeak,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get sourceLevel => $composableBuilder(
    column: $table.sourceLevel,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get rawJson => $composableBuilder(
    column: $table.rawJson,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<double> get lat => $composableBuilder(
    column: $table.lat,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<double> get lon => $composableBuilder(
    column: $table.lon,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get photoPath => $composableBuilder(
    column: $table.photoPath,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get photoSha => $composableBuilder(
    column: $table.photoSha,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get note => $composableBuilder(
    column: $table.note,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<DateTime> get createdAt => $composableBuilder(
    column: $table.createdAt,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get status => $composableBuilder(
    column: $table.status,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get resultJson => $composableBuilder(
    column: $table.resultJson,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get error => $composableBuilder(
    column: $table.error,
    builder: (column) => ColumnOrderings(column),
  );
}

class $$DetectionsTableAnnotationComposer
    extends Composer<_$AppDatabase, $DetectionsTable> {
  $$DetectionsTableAnnotationComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  GeneratedColumn<String> get id =>
      $composableBuilder(column: $table.id, builder: (column) => column);

  GeneratedColumn<String> get userId =>
      $composableBuilder(column: $table.userId, builder: (column) => column);

  GeneratedColumn<String> get taskId =>
      $composableBuilder(column: $table.taskId, builder: (column) => column);

  GeneratedColumn<String> get pointId =>
      $composableBuilder(column: $table.pointId, builder: (column) => column);

  GeneratedColumn<String> get pointCode =>
      $composableBuilder(column: $table.pointCode, builder: (column) => column);

  GeneratedColumn<String> get repairId =>
      $composableBuilder(column: $table.repairId, builder: (column) => column);

  GeneratedColumn<String> get kind =>
      $composableBuilder(column: $table.kind, builder: (column) => column);

  GeneratedColumn<String> get method =>
      $composableBuilder(column: $table.method, builder: (column) => column);

  GeneratedColumn<DateTime> get startedAt =>
      $composableBuilder(column: $table.startedAt, builder: (column) => column);

  GeneratedColumn<DateTime> get endedAt =>
      $composableBuilder(column: $table.endedAt, builder: (column) => column);

  GeneratedColumn<String> get instrumentId => $composableBuilder(
    column: $table.instrumentId,
    builder: (column) => column,
  );

  GeneratedColumn<double> get reading =>
      $composableBuilder(column: $table.reading, builder: (column) => column);

  GeneratedColumn<double> get background => $composableBuilder(
    column: $table.background,
    builder: (column) => column,
  );

  GeneratedColumn<double> get dilution =>
      $composableBuilder(column: $table.dilution, builder: (column) => column);

  GeneratedColumn<bool> get flameout =>
      $composableBuilder(column: $table.flameout, builder: (column) => column);

  GeneratedColumn<bool> get visualLeak => $composableBuilder(
    column: $table.visualLeak,
    builder: (column) => column,
  );

  GeneratedColumn<String> get sourceLevel => $composableBuilder(
    column: $table.sourceLevel,
    builder: (column) => column,
  );

  GeneratedColumn<String> get rawJson =>
      $composableBuilder(column: $table.rawJson, builder: (column) => column);

  GeneratedColumn<double> get lat =>
      $composableBuilder(column: $table.lat, builder: (column) => column);

  GeneratedColumn<double> get lon =>
      $composableBuilder(column: $table.lon, builder: (column) => column);

  GeneratedColumn<String> get photoPath =>
      $composableBuilder(column: $table.photoPath, builder: (column) => column);

  GeneratedColumn<String> get photoSha =>
      $composableBuilder(column: $table.photoSha, builder: (column) => column);

  GeneratedColumn<String> get note =>
      $composableBuilder(column: $table.note, builder: (column) => column);

  GeneratedColumn<DateTime> get createdAt =>
      $composableBuilder(column: $table.createdAt, builder: (column) => column);

  GeneratedColumn<String> get status =>
      $composableBuilder(column: $table.status, builder: (column) => column);

  GeneratedColumn<String> get resultJson => $composableBuilder(
    column: $table.resultJson,
    builder: (column) => column,
  );

  GeneratedColumn<String> get error =>
      $composableBuilder(column: $table.error, builder: (column) => column);
}

class $$DetectionsTableTableManager
    extends
        RootTableManager<
          _$AppDatabase,
          $DetectionsTable,
          DetectionRow,
          $$DetectionsTableFilterComposer,
          $$DetectionsTableOrderingComposer,
          $$DetectionsTableAnnotationComposer,
          $$DetectionsTableCreateCompanionBuilder,
          $$DetectionsTableUpdateCompanionBuilder,
          (
            DetectionRow,
            BaseReferences<_$AppDatabase, $DetectionsTable, DetectionRow>,
          ),
          DetectionRow,
          PrefetchHooks Function()
        > {
  $$DetectionsTableTableManager(_$AppDatabase db, $DetectionsTable table)
    : super(
        TableManagerState(
          db: db,
          table: table,
          createFilteringComposer: () =>
              $$DetectionsTableFilterComposer($db: db, $table: table),
          createOrderingComposer: () =>
              $$DetectionsTableOrderingComposer($db: db, $table: table),
          createComputedFieldComposer: () =>
              $$DetectionsTableAnnotationComposer($db: db, $table: table),
          updateCompanionCallback:
              ({
                Value<String> id = const Value.absent(),
                Value<String> userId = const Value.absent(),
                Value<String?> taskId = const Value.absent(),
                Value<String> pointId = const Value.absent(),
                Value<String> pointCode = const Value.absent(),
                Value<String?> repairId = const Value.absent(),
                Value<String> kind = const Value.absent(),
                Value<String> method = const Value.absent(),
                Value<DateTime> startedAt = const Value.absent(),
                Value<DateTime> endedAt = const Value.absent(),
                Value<String?> instrumentId = const Value.absent(),
                Value<double?> reading = const Value.absent(),
                Value<double?> background = const Value.absent(),
                Value<double> dilution = const Value.absent(),
                Value<bool> flameout = const Value.absent(),
                Value<bool?> visualLeak = const Value.absent(),
                Value<String> sourceLevel = const Value.absent(),
                Value<String?> rawJson = const Value.absent(),
                Value<double?> lat = const Value.absent(),
                Value<double?> lon = const Value.absent(),
                Value<String?> photoPath = const Value.absent(),
                Value<String?> photoSha = const Value.absent(),
                Value<String> note = const Value.absent(),
                Value<DateTime> createdAt = const Value.absent(),
                Value<String> status = const Value.absent(),
                Value<String?> resultJson = const Value.absent(),
                Value<String?> error = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => DetectionsCompanion(
                id: id,
                userId: userId,
                taskId: taskId,
                pointId: pointId,
                pointCode: pointCode,
                repairId: repairId,
                kind: kind,
                method: method,
                startedAt: startedAt,
                endedAt: endedAt,
                instrumentId: instrumentId,
                reading: reading,
                background: background,
                dilution: dilution,
                flameout: flameout,
                visualLeak: visualLeak,
                sourceLevel: sourceLevel,
                rawJson: rawJson,
                lat: lat,
                lon: lon,
                photoPath: photoPath,
                photoSha: photoSha,
                note: note,
                createdAt: createdAt,
                status: status,
                resultJson: resultJson,
                error: error,
                rowid: rowid,
              ),
          createCompanionCallback:
              ({
                required String id,
                required String userId,
                Value<String?> taskId = const Value.absent(),
                required String pointId,
                Value<String> pointCode = const Value.absent(),
                Value<String?> repairId = const Value.absent(),
                required String kind,
                required String method,
                required DateTime startedAt,
                required DateTime endedAt,
                Value<String?> instrumentId = const Value.absent(),
                Value<double?> reading = const Value.absent(),
                Value<double?> background = const Value.absent(),
                Value<double> dilution = const Value.absent(),
                Value<bool> flameout = const Value.absent(),
                Value<bool?> visualLeak = const Value.absent(),
                required String sourceLevel,
                Value<String?> rawJson = const Value.absent(),
                Value<double?> lat = const Value.absent(),
                Value<double?> lon = const Value.absent(),
                Value<String?> photoPath = const Value.absent(),
                Value<String?> photoSha = const Value.absent(),
                Value<String> note = const Value.absent(),
                required DateTime createdAt,
                Value<String> status = const Value.absent(),
                Value<String?> resultJson = const Value.absent(),
                Value<String?> error = const Value.absent(),
                Value<int> rowid = const Value.absent(),
              }) => DetectionsCompanion.insert(
                id: id,
                userId: userId,
                taskId: taskId,
                pointId: pointId,
                pointCode: pointCode,
                repairId: repairId,
                kind: kind,
                method: method,
                startedAt: startedAt,
                endedAt: endedAt,
                instrumentId: instrumentId,
                reading: reading,
                background: background,
                dilution: dilution,
                flameout: flameout,
                visualLeak: visualLeak,
                sourceLevel: sourceLevel,
                rawJson: rawJson,
                lat: lat,
                lon: lon,
                photoPath: photoPath,
                photoSha: photoSha,
                note: note,
                createdAt: createdAt,
                status: status,
                resultJson: resultJson,
                error: error,
                rowid: rowid,
              ),
          withReferenceMapper: (p0) => p0
              .map((e) => (e.readTable(table), BaseReferences(db, table, e)))
              .toList(),
          prefetchHooksCallback: null,
        ),
      );
}

typedef $$DetectionsTableProcessedTableManager =
    ProcessedTableManager<
      _$AppDatabase,
      $DetectionsTable,
      DetectionRow,
      $$DetectionsTableFilterComposer,
      $$DetectionsTableOrderingComposer,
      $$DetectionsTableAnnotationComposer,
      $$DetectionsTableCreateCompanionBuilder,
      $$DetectionsTableUpdateCompanionBuilder,
      (
        DetectionRow,
        BaseReferences<_$AppDatabase, $DetectionsTable, DetectionRow>,
      ),
      DetectionRow,
      PrefetchHooks Function()
    >;
typedef $$OutboxTableCreateCompanionBuilder =
    OutboxCompanion Function({
      Value<int> seq,
      required String userId,
      required String kind,
      required String refId,
      Value<String?> path,
      Value<String?> body,
      Value<String?> filePath,
      Value<String?> needsSha,
      Value<String> label,
      Value<String> status,
      Value<int> attempts,
      Value<DateTime?> nextAttemptAt,
      Value<String?> lastError,
      Value<String?> resultJson,
      required DateTime createdAt,
      Value<DateTime?> doneAt,
    });
typedef $$OutboxTableUpdateCompanionBuilder =
    OutboxCompanion Function({
      Value<int> seq,
      Value<String> userId,
      Value<String> kind,
      Value<String> refId,
      Value<String?> path,
      Value<String?> body,
      Value<String?> filePath,
      Value<String?> needsSha,
      Value<String> label,
      Value<String> status,
      Value<int> attempts,
      Value<DateTime?> nextAttemptAt,
      Value<String?> lastError,
      Value<String?> resultJson,
      Value<DateTime> createdAt,
      Value<DateTime?> doneAt,
    });

class $$OutboxTableFilterComposer
    extends Composer<_$AppDatabase, $OutboxTable> {
  $$OutboxTableFilterComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnFilters<int> get seq => $composableBuilder(
    column: $table.seq,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get userId => $composableBuilder(
    column: $table.userId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get kind => $composableBuilder(
    column: $table.kind,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get refId => $composableBuilder(
    column: $table.refId,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get path => $composableBuilder(
    column: $table.path,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get body => $composableBuilder(
    column: $table.body,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get filePath => $composableBuilder(
    column: $table.filePath,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get needsSha => $composableBuilder(
    column: $table.needsSha,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get label => $composableBuilder(
    column: $table.label,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get status => $composableBuilder(
    column: $table.status,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<int> get attempts => $composableBuilder(
    column: $table.attempts,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<DateTime> get nextAttemptAt => $composableBuilder(
    column: $table.nextAttemptAt,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get lastError => $composableBuilder(
    column: $table.lastError,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<String> get resultJson => $composableBuilder(
    column: $table.resultJson,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<DateTime> get createdAt => $composableBuilder(
    column: $table.createdAt,
    builder: (column) => ColumnFilters(column),
  );

  ColumnFilters<DateTime> get doneAt => $composableBuilder(
    column: $table.doneAt,
    builder: (column) => ColumnFilters(column),
  );
}

class $$OutboxTableOrderingComposer
    extends Composer<_$AppDatabase, $OutboxTable> {
  $$OutboxTableOrderingComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  ColumnOrderings<int> get seq => $composableBuilder(
    column: $table.seq,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get userId => $composableBuilder(
    column: $table.userId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get kind => $composableBuilder(
    column: $table.kind,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get refId => $composableBuilder(
    column: $table.refId,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get path => $composableBuilder(
    column: $table.path,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get body => $composableBuilder(
    column: $table.body,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get filePath => $composableBuilder(
    column: $table.filePath,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get needsSha => $composableBuilder(
    column: $table.needsSha,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get label => $composableBuilder(
    column: $table.label,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get status => $composableBuilder(
    column: $table.status,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<int> get attempts => $composableBuilder(
    column: $table.attempts,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<DateTime> get nextAttemptAt => $composableBuilder(
    column: $table.nextAttemptAt,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get lastError => $composableBuilder(
    column: $table.lastError,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<String> get resultJson => $composableBuilder(
    column: $table.resultJson,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<DateTime> get createdAt => $composableBuilder(
    column: $table.createdAt,
    builder: (column) => ColumnOrderings(column),
  );

  ColumnOrderings<DateTime> get doneAt => $composableBuilder(
    column: $table.doneAt,
    builder: (column) => ColumnOrderings(column),
  );
}

class $$OutboxTableAnnotationComposer
    extends Composer<_$AppDatabase, $OutboxTable> {
  $$OutboxTableAnnotationComposer({
    required super.$db,
    required super.$table,
    super.joinBuilder,
    super.$addJoinBuilderToRootComposer,
    super.$removeJoinBuilderFromRootComposer,
  });
  GeneratedColumn<int> get seq =>
      $composableBuilder(column: $table.seq, builder: (column) => column);

  GeneratedColumn<String> get userId =>
      $composableBuilder(column: $table.userId, builder: (column) => column);

  GeneratedColumn<String> get kind =>
      $composableBuilder(column: $table.kind, builder: (column) => column);

  GeneratedColumn<String> get refId =>
      $composableBuilder(column: $table.refId, builder: (column) => column);

  GeneratedColumn<String> get path =>
      $composableBuilder(column: $table.path, builder: (column) => column);

  GeneratedColumn<String> get body =>
      $composableBuilder(column: $table.body, builder: (column) => column);

  GeneratedColumn<String> get filePath =>
      $composableBuilder(column: $table.filePath, builder: (column) => column);

  GeneratedColumn<String> get needsSha =>
      $composableBuilder(column: $table.needsSha, builder: (column) => column);

  GeneratedColumn<String> get label =>
      $composableBuilder(column: $table.label, builder: (column) => column);

  GeneratedColumn<String> get status =>
      $composableBuilder(column: $table.status, builder: (column) => column);

  GeneratedColumn<int> get attempts =>
      $composableBuilder(column: $table.attempts, builder: (column) => column);

  GeneratedColumn<DateTime> get nextAttemptAt => $composableBuilder(
    column: $table.nextAttemptAt,
    builder: (column) => column,
  );

  GeneratedColumn<String> get lastError =>
      $composableBuilder(column: $table.lastError, builder: (column) => column);

  GeneratedColumn<String> get resultJson => $composableBuilder(
    column: $table.resultJson,
    builder: (column) => column,
  );

  GeneratedColumn<DateTime> get createdAt =>
      $composableBuilder(column: $table.createdAt, builder: (column) => column);

  GeneratedColumn<DateTime> get doneAt =>
      $composableBuilder(column: $table.doneAt, builder: (column) => column);
}

class $$OutboxTableTableManager
    extends
        RootTableManager<
          _$AppDatabase,
          $OutboxTable,
          OutboxItem,
          $$OutboxTableFilterComposer,
          $$OutboxTableOrderingComposer,
          $$OutboxTableAnnotationComposer,
          $$OutboxTableCreateCompanionBuilder,
          $$OutboxTableUpdateCompanionBuilder,
          (OutboxItem, BaseReferences<_$AppDatabase, $OutboxTable, OutboxItem>),
          OutboxItem,
          PrefetchHooks Function()
        > {
  $$OutboxTableTableManager(_$AppDatabase db, $OutboxTable table)
    : super(
        TableManagerState(
          db: db,
          table: table,
          createFilteringComposer: () =>
              $$OutboxTableFilterComposer($db: db, $table: table),
          createOrderingComposer: () =>
              $$OutboxTableOrderingComposer($db: db, $table: table),
          createComputedFieldComposer: () =>
              $$OutboxTableAnnotationComposer($db: db, $table: table),
          updateCompanionCallback:
              ({
                Value<int> seq = const Value.absent(),
                Value<String> userId = const Value.absent(),
                Value<String> kind = const Value.absent(),
                Value<String> refId = const Value.absent(),
                Value<String?> path = const Value.absent(),
                Value<String?> body = const Value.absent(),
                Value<String?> filePath = const Value.absent(),
                Value<String?> needsSha = const Value.absent(),
                Value<String> label = const Value.absent(),
                Value<String> status = const Value.absent(),
                Value<int> attempts = const Value.absent(),
                Value<DateTime?> nextAttemptAt = const Value.absent(),
                Value<String?> lastError = const Value.absent(),
                Value<String?> resultJson = const Value.absent(),
                Value<DateTime> createdAt = const Value.absent(),
                Value<DateTime?> doneAt = const Value.absent(),
              }) => OutboxCompanion(
                seq: seq,
                userId: userId,
                kind: kind,
                refId: refId,
                path: path,
                body: body,
                filePath: filePath,
                needsSha: needsSha,
                label: label,
                status: status,
                attempts: attempts,
                nextAttemptAt: nextAttemptAt,
                lastError: lastError,
                resultJson: resultJson,
                createdAt: createdAt,
                doneAt: doneAt,
              ),
          createCompanionCallback:
              ({
                Value<int> seq = const Value.absent(),
                required String userId,
                required String kind,
                required String refId,
                Value<String?> path = const Value.absent(),
                Value<String?> body = const Value.absent(),
                Value<String?> filePath = const Value.absent(),
                Value<String?> needsSha = const Value.absent(),
                Value<String> label = const Value.absent(),
                Value<String> status = const Value.absent(),
                Value<int> attempts = const Value.absent(),
                Value<DateTime?> nextAttemptAt = const Value.absent(),
                Value<String?> lastError = const Value.absent(),
                Value<String?> resultJson = const Value.absent(),
                required DateTime createdAt,
                Value<DateTime?> doneAt = const Value.absent(),
              }) => OutboxCompanion.insert(
                seq: seq,
                userId: userId,
                kind: kind,
                refId: refId,
                path: path,
                body: body,
                filePath: filePath,
                needsSha: needsSha,
                label: label,
                status: status,
                attempts: attempts,
                nextAttemptAt: nextAttemptAt,
                lastError: lastError,
                resultJson: resultJson,
                createdAt: createdAt,
                doneAt: doneAt,
              ),
          withReferenceMapper: (p0) => p0
              .map((e) => (e.readTable(table), BaseReferences(db, table, e)))
              .toList(),
          prefetchHooksCallback: null,
        ),
      );
}

typedef $$OutboxTableProcessedTableManager =
    ProcessedTableManager<
      _$AppDatabase,
      $OutboxTable,
      OutboxItem,
      $$OutboxTableFilterComposer,
      $$OutboxTableOrderingComposer,
      $$OutboxTableAnnotationComposer,
      $$OutboxTableCreateCompanionBuilder,
      $$OutboxTableUpdateCompanionBuilder,
      (OutboxItem, BaseReferences<_$AppDatabase, $OutboxTable, OutboxItem>),
      OutboxItem,
      PrefetchHooks Function()
    >;

class $AppDatabaseManager {
  final _$AppDatabase _db;
  $AppDatabaseManager(this._db);
  $$KvEntriesTableTableManager get kvEntries =>
      $$KvEntriesTableTableManager(_db, _db.kvEntries);
  $$TasksTableTableManager get tasks =>
      $$TasksTableTableManager(_db, _db.tasks);
  $$TaskPointsTableTableManager get taskPoints =>
      $$TaskPointsTableTableManager(_db, _db.taskPoints);
  $$PointGroupsTableTableManager get pointGroups =>
      $$PointGroupsTableTableManager(_db, _db.pointGroups);
  $$InstrumentsTableTableManager get instruments =>
      $$InstrumentsTableTableManager(_db, _db.instruments);
  $$DetectionsTableTableManager get detections =>
      $$DetectionsTableTableManager(_db, _db.detections);
  $$OutboxTableTableManager get outbox =>
      $$OutboxTableTableManager(_db, _db.outbox);
}
