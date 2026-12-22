import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/material.dart';

import '../../app/services.dart';
import '../../core/json.dart';
import '../../core/location.dart';
import '../../core/time.dart';
import '../../data/bundle.dart';
import '../../data/db.dart';
import '../../instruments/driver.dart';
import '../../instruments/dwell.dart';
import '../../instruments/hub.dart';
import '../../sync/recorder.dart';
import '../camera_page.dart';
import '../common.dart';
import '../instrument_page.dart';
import '../widgets/marked_photo.dart';
import 'point_status.dart';

/// Everything the detection page needs about the point being measured.
class DetectionTarget {
  DetectionTarget({
    required this.pointId,
    required this.code,
    required this.kind,
    required this.qc,
    required this.instruments,
    this.taskId,
    this.repairId,
    this.seq,
    this.component = '',
    this.medium = '',
    this.material,
    this.sizeMm,
    this.tagNo,
    this.groupCode,
    this.location,
    this.photoId,
    this.photoSha,
    this.x,
    this.y,
    this.threshold,
    this.thresholdRef,
    this.accessible = true,
    this.last,
  });

  final String pointId;
  final String code;

  /// periodic, visual, retest …
  final String kind;
  final QcParams qc;
  final List<InstrumentRow> instruments;
  final String? taskId;
  final String? repairId;
  final int? seq;
  final String component;
  final String medium;
  final String? material;
  final double? sizeMm;
  final String? tagNo;
  final String? groupCode;
  final String? location;
  final String? photoId;
  final String? photoSha;
  final double? x;
  final double? y;
  final double? threshold;
  final String? thresholdRef;
  final bool accessible;
  final LastDetection? last;

  bool get visual => kind == 'visual';
}

InstrumentRow instrumentRow(BundleInstrument i) => InstrumentRow(
      id: i.id,
      model: i.model,
      serial: i.serial,
      detectorType: i.detectorType,
      driver: i.driver,
      calibrationDue: i.calibrationDue,
    );

Future<DetectionTarget> loadTaskTarget(AppServices s, String taskId, String pointId) async {
  final task = await s.db.task(taskId);
  if (task == null) throw StateError('task $taskId not on this phone');
  final p = (await s.db.points(taskId)).firstWhere((x) => x.pointId == pointId);
  final extra = TaskExtra(task.extraJson == null ? <String, Object?>{} : asMap(jsonDecode(task.extraJson!)));
  final group = p.groupId == null ? null : await s.db.group(p.groupId!);
  final fromBundle = extra.instruments.map(instrumentRow).toList();
  final visual = !p.accessible || task.kind == 'visual';
  return DetectionTarget(
    pointId: p.pointId,
    code: p.code,
    kind: visual ? 'visual' : task.kind,
    qc: extra.qc,
    instruments: fromBundle.isNotEmpty ? fromBundle : await s.db.allInstruments(),
    taskId: taskId,
    seq: p.seq,
    component: p.component,
    medium: p.medium,
    material: p.material,
    sizeMm: p.sizeMm,
    tagNo: p.tagNo,
    groupCode: p.groupCode,
    location: group?.location,
    photoId: p.photoId,
    photoSha: group?.photoSha,
    x: p.x,
    y: p.y,
    threshold: p.threshold,
    thresholdRef: p.thresholdRef,
    accessible: p.accessible,
    last: p.lastJson == null ? null : LastDetection(asMap(jsonDecode(p.lastJson!))),
  );
}

/// Measures one point: marked photo, point facts, live instrument readings (maximum over the
/// dwell), manual or visual entry, evidence photo. Saves locally and queues the upload; shows
/// the server's verdict once uploaded.
class DetectionPage extends StatefulWidget {
  const DetectionPage.task({super.key, required String this.taskId, required String this.pointId}) : target = null;

  const DetectionPage.target({super.key, required DetectionTarget this.target})
      : taskId = null,
        pointId = null;

  final String? taskId;
  final String? pointId;
  final DetectionTarget? target;

  @override
  State<DetectionPage> createState() => _DetectionPageState();
}

class _DetectionPageState extends State<DetectionPage> {
  DetectionTarget? _target;
  Object? _loadError;
  bool _loaded = false;

  InstrumentRow? _instrument;
  final _rec = DwellRecorder();
  StreamSubscription<InstrumentSample>? _sub;
  Timer? _ticker;
  final DateTime _openedAt = DateTime.now();
  DwellResult? _result;
  bool _manual = false;
  bool? _visualLeak;
  CapturedPhoto? _photo;
  double? _lat;
  double? _lon;
  bool _saving = false;
  String? _savedId;
  DriverState? _hubState;
  InstrumentHub? _hub;

  final _reading = TextEditingController();
  final _background = TextEditingController();
  final _dilution = TextEditingController(text: '1');
  final _note = TextEditingController();

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_loaded) return;
    _loaded = true;
    unawaited(_load());
  }

  Future<void> _load() async {
    final s = Services.of(context);
    try {
      final target = widget.target ?? await loadTaskTarget(s, widget.taskId!, widget.pointId!);
      final lastInst = await s.db.getKv('last_instrument');
      final lastBg = await s.db.getKv('last_background');
      if (!mounted) return;
      setState(() {
        _target = target;
        _instrument = target.instruments.where((i) => i.id == lastInst).firstOrNull ??
            (target.instruments.length == 1 ? target.instruments.first : null);
        _rec.channel = channelForDetectorType(_instrument?.detectorType);
        if (lastBg != null) _background.text = lastBg;
      });
      _hub = s.hub;
      _sub = s.hub.samples.listen(_onSample);
      _hubState = s.hub.state;
      s.hub.addListener(_onHub);
    } catch (e) {
      if (mounted) setState(() => _loadError = e);
    }
  }

  void _onHub() {
    final hub = _hub!;
    final st = hub.state;
    if (st != _hubState) {
      if (_hubState == DriverState.connected && st != DriverState.connected) _rec.interrupt('link');
      _hubState = st;
      // A new driver: resubscribe to its sample stream.
      unawaited(_sub?.cancel());
      _sub = hub.samples.listen(_onSample);
    }
    if (mounted) setState(() {});
  }

  void _onSample(InstrumentSample sample) {
    if (_rec.running) {
      _rec.add(sample);
      if (sample.hasFix) {
        _lat = sample.lat;
        _lon = sample.lon;
      }
    }
  }

  @override
  void dispose() {
    unawaited(_sub?.cancel());
    _ticker?.cancel();
    _hub?.removeListener(_onHub);
    _reading.dispose();
    _background.dispose();
    _dilution.dispose();
    _note.dispose();
    super.dispose();
  }

  void _start() {
    setState(() {
      _result = null;
      _manual = false;
      _rec.channel = channelForDetectorType(_instrument?.detectorType);
      _rec.start();
    });
    _ticker?.cancel();
    _ticker = Timer.periodic(const Duration(milliseconds: 500), (_) {
      if (mounted) setState(() {});
    });
    unawaited(_locate());
  }

  Future<void> _locate() async {
    final pos = await currentLocation();
    if (pos != null && _lat == null && mounted) {
      setState(() {
        _lat = pos.$1;
        _lon = pos.$2;
      });
    }
  }

  void _stop() {
    _ticker?.cancel();
    final r = _rec.stop();
    setState(() {
      _result = r;
      _manual = r.validCount == 0;
    });
  }

  void _cancelDwell() {
    _ticker?.cancel();
    setState(() {
      _rec.cancel();
      _result = null;
    });
  }

  bool get _directReading => _result != null && !_manual && _result!.validCount > 0 && _result!.max != null;

  Future<void> _save() async {
    final s = Services.of(context);
    final t = tr(context);
    final target = _target!;
    final uid = s.session.user?.id;
    if (uid == null) return;
    final double? bg = _background.text.trim().isEmpty ? null : parseNum(_background.text);
    final dilution = parseNum(_dilution.text) ?? 1;
    DetectionDraft draft;
    if (target.visual) {
      if (_visualLeak == null) {
        showSnack(context, t.chooseVisual);
        return;
      }
      draft = DetectionDraft(
        pointId: target.pointId,
        taskId: target.taskId,
        pointCode: target.code,
        repairId: target.repairId,
        kind: 'visual',
        method: 'visual',
        startedAt: _openedAt,
        endedAt: DateTime.now(),
        sourceLevel: 'manual',
        visualLeak: _visualLeak,
        lat: _lat,
        lon: _lon,
        photo: _photo,
        note: _note.text.trim(),
      );
    } else {
      final r = _result;
      if (r == null) {
        showSnack(context, t.needDwell);
        return;
      }
      if (_instrument == null) {
        showSnack(context, t.chooseInstrument);
        return;
      }
      final reading = _directReading ? r.max : parseNum(_reading.text);
      if (reading == null || reading < 0) {
        showSnack(context, t.needReading);
        return;
      }
      if (_background.text.trim().isNotEmpty && bg == null) {
        showSnack(context, t.badNumber);
        return;
      }
      if (dilution < 1) {
        showSnack(context, t.badDilution);
        return;
      }
      draft = DetectionDraft(
        pointId: target.pointId,
        taskId: target.taskId,
        pointCode: target.code,
        repairId: target.repairId,
        kind: target.kind,
        method: 'instrument',
        startedAt: r.startedAt,
        endedAt: r.endedAt,
        sourceLevel: _directReading ? 'direct' : 'manual',
        instrumentId: _instrument!.id,
        reading: reading,
        background: bg,
        dilution: dilution,
        flameout: r.sampleCount > 0 && r.flameout,
        raw: _directReading ? r.rawJson() : null,
        lat: _lat,
        lon: _lon,
        photo: _photo,
        note: _note.text.trim(),
      );
    }
    setState(() => _saving = true);
    try {
      final id = await s.recorder.saveDetection(uid, draft);
      if (bg != null) await s.db.setKv('last_background', fmtNum(bg));
      if (_instrument != null) await s.db.setKv('last_instrument', _instrument!.id);
      if (mounted) setState(() => _savedId = id);
    } catch (e) {
      if (mounted) showSnack(context, errorText(context, e));
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  Future<void> _next() async {
    final s = Services.of(context);
    final target = _target!;
    final taskId = target.taskId;
    if (taskId == null) {
      Navigator.pop(context);
      return;
    }
    final points = await s.db.points(taskId);
    final local = await s.db.watchTaskDetections(taskId).first;
    final next = nextTodo(buildViews(points, local), target.seq ?? 0);
    if (!mounted) return;
    if (next == null) {
      showSnack(context, tr(context).allDone);
      Navigator.pop(context);
      return;
    }
    await Navigator.pushReplacement(
      context,
      MaterialPageRoute<void>(builder: (_) => DetectionPage.task(taskId: taskId, pointId: next.point.pointId)),
    );
  }

  File? _photoFile(AppServices s, DetectionTarget t) {
    if (t.photoId != null) {
      final f = s.photos.markedFile(t.photoId!);
      if (f.existsSync()) return f;
    }
    if (t.photoSha != null) {
      final f = s.photos.thumbFile(t.photoSha!);
      if (f.existsSync()) return f;
    }
    return null;
  }

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final s = Services.of(context);
    final target = _target;
    if (target == null) {
      return Scaffold(
        appBar: AppBar(),
        body: Center(child: _loadError == null ? const CircularProgressIndicator() : Text('$_loadError')),
      );
    }
    final title = target.kind == 'retest' ? t.retest : (target.seq == null ? target.code : t.pointNo(target.seq!));
    return PopScope(
      canPop: !_rec.running,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop) showSnack(context, t.dwellRunning);
      },
      child: Scaffold(
        appBar: AppBar(title: Text(title)),
        body: ListView(
          padding: const EdgeInsets.only(bottom: 32),
          children: [
            MarkedPhoto(file: _photoFile(s, target), x: target.x, y: target.y),
            _PointInfo(target: target),
            if (_savedId != null) ...[
              _Verdict(detectionId: _savedId!),
              Padding(
                padding: const EdgeInsets.all(16),
                child: Row(children: [
                  Expanded(child: OutlinedButton(onPressed: () => Navigator.pop(context), child: Text(t.back))),
                  if (target.taskId != null) ...[
                    const SizedBox(width: 12),
                    Expanded(child: FilledButton(onPressed: _next, child: Text(t.nextPoint))),
                  ],
                ]),
              ),
            ] else ...[
              if (target.visual) _visualForm(t) else _instrumentForm(t, s),
              _commonFields(t),
              Padding(
                padding: const EdgeInsets.all(16),
                child: FilledButton.icon(
                  icon: _saving ? const SizedBox(width: 18, height: 18, child: CircularProgressIndicator(strokeWidth: 2)) : const Icon(Icons.save_outlined),
                  label: Text(t.save),
                  onPressed: _saving || _rec.running ? null : _save,
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }

  Widget _visualForm(L10n t) {
    return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
      SectionTitle(t.visualDetection),
      Padding(
        padding: const EdgeInsets.symmetric(horizontal: 16),
        child: Text(t.visualHint, style: Theme.of(context).textTheme.bodySmall),
      ),
      RadioGroup<bool>(
        groupValue: _visualLeak,
        onChanged: (v) => setState(() => _visualLeak = v),
        child: Column(children: [
          RadioListTile<bool>(value: false, title: Text(t.visualNoLeak)),
          RadioListTile<bool>(value: true, title: Text(t.visualLeak)),
        ]),
      ),
    ]);
  }

  Widget _instrumentForm(L10n t, AppServices s) {
    final theme = Theme.of(context);
    final target = _target!;
    final hub = s.hub;
    final live = hub.last?.value(_rec.channel);
    final liveOut = hub.last?.flameout(_rec.channel) ?? false;
    final minDwell = target.qc.minDwellSeconds;
    final elapsed = _rec.elapsed.inMilliseconds / 1000;
    final canStop = _rec.running && elapsed >= minDwell;
    final r = _result;
    return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
      SectionTitle(t.instrumentDetection),
      Padding(
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
        child: DropdownButtonFormField<String>(
          initialValue: _instrument?.id,
          isExpanded: true,
          decoration: InputDecoration(labelText: t.instrument),
          items: [
            for (final i in target.instruments)
              DropdownMenuItem(value: i.id, child: Text('${i.model} ${i.serial} (${i.detectorType})', overflow: TextOverflow.ellipsis)),
          ],
          onChanged: _rec.running
              ? null
              : (id) => setState(() {
                    _instrument = target.instruments.firstWhere((i) => i.id == id);
                    _rec.channel = channelForDetectorType(_instrument!.detectorType);
                  }),
        ),
      ),
      if (target.instruments.isEmpty)
        Padding(padding: const EdgeInsets.symmetric(horizontal: 16), child: Text(t.noInstruments, style: TextStyle(color: theme.colorScheme.error))),
      Card(
        margin: const EdgeInsets.fromLTRB(16, 8, 16, 4),
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Row(children: [
              Icon(Icons.sensors, color: hub.connected ? okColor : theme.colorScheme.outline, size: 18),
              const SizedBox(width: 6),
              Expanded(child: Text(hub.connected ? '${hub.driver!.label} · ${_rec.channel.name.toUpperCase()}' : t.noLiveInstrument, style: theme.textTheme.bodySmall)),
              TextButton(
                onPressed: () => Navigator.push(context, MaterialPageRoute<void>(builder: (_) => const InstrumentPage())),
                child: Text(hub.connected ? t.instrument : t.connect),
              ),
            ]),
            if (hub.connected)
              Text(
                liveOut ? t.flameoutShort : '${fmtNum(live)} μmol/mol',
                style: theme.textTheme.displaySmall?.copyWith(color: liveOut ? leakColor : null),
              ),
            const SizedBox(height: 8),
            if (_rec.running) ...[
              LinearProgressIndicator(value: (elapsed / minDwell).clamp(0, 1).toDouble()),
              const SizedBox(height: 4),
              Text(
                canStop ? t.dwellElapsed(elapsed.toStringAsFixed(0)) : t.dwellRemaining((minDwell - elapsed).ceil()),
                style: theme.textTheme.bodySmall,
              ),
              if (_rec.currentMax != null) Text(t.dwellMax(fmtNum(_rec.currentMax)), style: theme.textTheme.titleMedium),
              if (_rec.flameout) Text(t.flameoutWarning, style: const TextStyle(color: leakColor)),
              const SizedBox(height: 8),
              Row(children: [
                Expanded(child: OutlinedButton(onPressed: _cancelDwell, child: Text(t.cancel))),
                const SizedBox(width: 12),
                Expanded(child: FilledButton(onPressed: canStop ? _stop : null, child: Text(t.stopDwell))),
              ]),
            ] else if (r == null)
              FilledButton.icon(
                icon: const Icon(Icons.play_arrow),
                label: Text(t.startDwell(minDwell.toStringAsFixed(0))),
                onPressed: _start,
              )
            else ...[
              Text(t.dwellDone(displayTime(r.startedAt), r.duration.inSeconds), style: theme.textTheme.bodySmall),
              if (r.validCount > 0) Text(t.dwellResult(fmtNum(r.max), r.validCount), style: theme.textTheme.titleMedium),
              if (r.flameout) Text(t.flameoutWarning, style: const TextStyle(color: leakColor)),
              if (r.validCount == 0) Text(t.noDirectReading, style: theme.textTheme.bodySmall),
              TextButton.icon(onPressed: _start, icon: const Icon(Icons.replay), label: Text(t.redoDwell)),
            ],
          ]),
        ),
      ),
      if (r != null) ...[
        if (r.validCount > 0)
          SwitchListTile(
            title: Text(t.manualEntry),
            subtitle: Text(t.manualEntryHint),
            value: _manual,
            onChanged: (v) => setState(() => _manual = v),
          ),
        if (_manual || r.validCount == 0)
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 4),
            child: TextField(
              controller: _reading,
              keyboardType: const TextInputType.numberWithOptions(decimal: true),
              decoration: InputDecoration(labelText: t.readingManual, suffixText: 'μmol/mol'),
            ),
          ),
      ],
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 4),
        child: Row(children: [
          Expanded(
            child: TextField(
              controller: _background,
              keyboardType: const TextInputType.numberWithOptions(decimal: true),
              decoration: InputDecoration(labelText: t.background, suffixText: 'μmol/mol'),
            ),
          ),
          const SizedBox(width: 12),
          SizedBox(
            width: 96,
            child: TextField(
              controller: _dilution,
              keyboardType: const TextInputType.numberWithOptions(decimal: true),
              decoration: InputDecoration(labelText: t.dilution),
            ),
          ),
        ]),
      ),
    ]);
  }

  Widget _commonFields(L10n t) {
    final photo = _photo;
    return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
      SectionTitle(t.evidence),
      Padding(
        padding: const EdgeInsets.symmetric(horizontal: 16),
        child: Row(children: [
          if (photo != null)
            Padding(
              padding: const EdgeInsets.only(right: 12),
              child: ClipRRect(borderRadius: BorderRadius.circular(8), child: Image.file(File(photo.path), width: 72, height: 72, fit: BoxFit.cover)),
            ),
          OutlinedButton.icon(
            icon: const Icon(Icons.photo_camera_outlined),
            label: Text(photo == null ? t.takePhoto : t.retakePhoto),
            onPressed: () async {
              final p = await CameraPage.take(context);
              if (p != null && mounted) setState(() => _photo = p);
            },
          ),
        ]),
      ),
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
        child: TextField(controller: _note, maxLines: 2, decoration: InputDecoration(labelText: t.note)),
      ),
      if (_lat != null)
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 6, 16, 0),
          child: Text('${t.location}: ${_lat!.toStringAsFixed(5)}, ${_lon!.toStringAsFixed(5)}', style: Theme.of(context).textTheme.bodySmall),
        ),
    ]);
  }
}

class _PointInfo extends StatelessWidget {
  const _PointInfo({required this.target});

  final DetectionTarget target;

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final theme = Theme.of(context);
    final last = target.last;
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        SelectableText(target.code, style: theme.textTheme.titleMedium?.copyWith(fontFamily: 'monospace')),
        const SizedBox(height: 6),
        InfoRow(t.componentLabel, '${t.component(target.component)} · ${t.medium(target.medium)}'),
        if (target.material != null) InfoRow(t.material, target.material!),
        if (target.sizeMm != null) InfoRow(t.size, '${fmtNum(target.sizeMm)} mm'),
        InfoRow(t.groupLabel, [target.groupCode, target.tagNo, target.location].whereType<String>().where((x) => x.isNotEmpty).join(' · ')),
        if (!target.accessible) InfoRow(t.accessibility, t.inaccessible, valueStyle: TextStyle(color: theme.colorScheme.error)),
        if (target.threshold != null)
          InfoRow(t.thresholdLabel, t.thresholdHint(fmtNum(target.threshold), target.thresholdRef ?? '')),
        if (last != null)
          InfoRow(t.lastDetection, '${fmtNum(last.sv)} μmol/mol · ${last.isLeak ? t.leak : t.noLeak} · ${displayDate(last.startedAt)} ${last.detector}'),
      ]),
    );
  }
}

/// The server's verdict for a saved record (or its upload state).
class _Verdict extends StatelessWidget {
  const _Verdict({required this.detectionId});

  final String detectionId;

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final s = Services.of(context);
    final theme = Theme.of(context);
    return StreamBuilder<DetectionRow?>(
      stream: s.db.watchDetection(detectionId),
      builder: (context, snap) {
        final d = snap.data;
        if (d == null) return const SizedBox.shrink();
        Widget body;
        Color color;
        if (d.status == 'pending') {
          color = pendingColor;
          body = Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text(t.savedPending, style: theme.textTheme.titleMedium?.copyWith(color: color)),
            Text(t.savedPendingHint),
          ]);
        } else if (d.status == 'rejected') {
          color = theme.colorScheme.error;
          body = Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text(t.statusRejected, style: theme.textTheme.titleMedium?.copyWith(color: color)),
            Text(d.error ?? ''),
          ]);
        } else {
          final r = asMap(jsonDecode(d.resultJson ?? '{}'));
          final leak = asBool(r['is_leak']) ?? false;
          color = leak ? leakColor : okColor;
          final warnings = asList(r['warnings']).map((w) => asStrOr(w)).toList();
          body = Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Text(leak ? t.verdictLeak : t.verdictNoLeak, style: theme.textTheme.titleLarge?.copyWith(color: color)),
            if (asDouble(r['sv']) != null) InfoRow(t.sv, '${fmtNum(asDouble(r['sv']))} μmol/mol'),
            if (asDouble(r['threshold']) != null) InfoRow(t.thresholdLabel, '${fmtNum(asDouble(r['threshold']))} μmol/mol'),
            if (asStr(r['rule_ref']) != null) InfoRow(t.ruleRef, asStr(r['rule_ref'])!),
            if ((asStr(r['repair_id']) ?? '').isNotEmpty) Text(t.repairOpened, style: const TextStyle(color: leakColor)),
            if (asStr(r['status']) == 'duplicate') Text(t.duplicateNote, style: theme.textTheme.bodySmall),
            for (final w in warnings) Text('⚠ $w', style: theme.textTheme.bodySmall),
          ]);
        }
        return Card(
          margin: const EdgeInsets.fromLTRB(16, 16, 16, 0),
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12), side: BorderSide(color: color, width: 1.5)),
          child: Padding(padding: const EdgeInsets.all(14), child: SizedBox(width: double.infinity, child: body)),
        );
      },
    );
  }
}
