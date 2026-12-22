import 'dart:io';

import 'package:drift/drift.dart' hide isNull, isNotNull;
import 'package:drift/native.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:smartldar/data/db.dart';

/// The schema of each released version is kept in `drift_schemas/schema_vN.sql`. A change to
/// the tables without a new schemaVersion and an upgrade step fails here.
///
/// For a new version N: bump schemaVersion, add the step to AppDatabase.migration.onUpgrade,
/// run once with SMARTLDAR_WRITE_SCHEMA=1 to write schema_vN.sql, and add an upgrade test that
/// builds a v(N-1) file from schema_v(N-1).sql, opens it with AppDatabase and compares the
/// result with schema_vN.sql.
Future<String> dumpSchema(AppDatabase db) async {
  final rows = await db
      .customSelect("SELECT type, name, sql FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' AND sql IS NOT NULL ORDER BY type DESC, name")
      .get();
  return '${rows.map((r) => '${r.read<String>('sql')};').join('\n')}\n';
}

void main() {
  setUpAll(() => driftRuntimeOptions.dontWarnAboutMultipleDatabases = true);

  test('a fresh database matches the recorded schema of its version', () async {
    final db = AppDatabase(NativeDatabase.memory());
    final schema = await dumpSchema(db);
    final golden = File('drift_schemas/schema_v${db.schemaVersion}.sql');
    if (Platform.environment['SMARTLDAR_WRITE_SCHEMA'] == '1') {
      golden.parent.createSync(recursive: true);
      golden.writeAsStringSync(schema);
    }
    expect(golden.existsSync(), isTrue, reason: 'record the schema: SMARTLDAR_WRITE_SCHEMA=1 flutter test test/data/db_schema_test.dart');
    expect(schema.replaceAll('\r\n', '\n'), golden.readAsStringSync().replaceAll('\r\n', '\n'));
    await db.close();
  });

  test('the recorded schema opens as the current version without migration', () async {
    // A database created from the recorded SQL (as an installed app would have it) opens
    // cleanly and keeps its data.
    final dir = Directory.systemTemp.createTempSync('smartldar_db');
    final file = File('${dir.path}/app.sqlite');
    final golden = File('drift_schemas/schema_v1.sql').readAsStringSync();
    final raw = NativeDatabase(file, setup: (d) {
      if (d.userVersion == 0) {
        for (final stmt in golden.split(';\n').where((s) => s.trim().isNotEmpty)) {
          d.execute(stmt);
        }
        d.execute("INSERT INTO kv_entries(key, value) VALUES ('server_url', 'http://h:18650')");
        d.userVersion = 1;
      }
    });
    final db = AppDatabase(raw);
    expect(await db.getKv('server_url'), 'http://h:18650');
    final fresh = AppDatabase(NativeDatabase.memory());
    expect(await dumpSchema(db), await dumpSchema(fresh));
    await fresh.close();
    await db.close();
    dir.deleteSync(recursive: true);
  });

  test('tables and indexes exist; reopening keeps data and the version', () async {
    final dir = Directory.systemTemp.createTempSync('smartldar_db');
    final file = File('${dir.path}/app.sqlite');
    var db = AppDatabase(NativeDatabase(file));
    final names = (await db.customSelect("SELECT name FROM sqlite_master WHERE type IN ('table','index') AND name NOT LIKE 'sqlite_%'").get())
        .map((r) => r.read<String>('name'))
        .toSet();
    expect(
        names,
        containsAll([
          'kv_entries',
          'tasks',
          'task_points',
          'point_groups',
          'instruments',
          'detections',
          'outbox',
          'idx_points_task_seq',
          'idx_detections_point',
          'idx_outbox_status',
        ]));
    await db.setKv('server_url', 'http://h:18650');
    await db.close();

    db = AppDatabase(NativeDatabase(file));
    expect(await db.getKv('server_url'), 'http://h:18650');
    final v = await db.customSelect('PRAGMA user_version').getSingle();
    expect(v.read<int>('user_version'), 1);
    await db.close();
    dir.deleteSync(recursive: true);
  });
}
