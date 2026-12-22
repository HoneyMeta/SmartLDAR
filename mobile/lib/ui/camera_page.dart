import 'dart:async';

import 'package:camera/camera.dart';
import 'package:flutter/material.dart';

import '../app/services.dart';
import '../sync/recorder.dart';
import 'common.dart';

/// In-app camera: the only way photos enter the app (no gallery import, docs/mobile-api.md
/// §4.1). Pops with a [CapturedPhoto].
class CameraPage extends StatefulWidget {
  const CameraPage({super.key});

  static Future<CapturedPhoto?> take(BuildContext context) =>
      Navigator.push<CapturedPhoto>(context, MaterialPageRoute(builder: (_) => const CameraPage()));

  @override
  State<CameraPage> createState() => _CameraPageState();
}

class _CameraPageState extends State<CameraPage> {
  CameraController? _ctrl;
  Object? _error;
  bool _shooting = false;

  @override
  void initState() {
    super.initState();
    unawaited(_init());
  }

  Future<void> _init() async {
    try {
      final cams = await availableCameras();
      if (cams.isEmpty) throw StateError('no camera');
      final back = cams.firstWhere((c) => c.lensDirection == CameraLensDirection.back, orElse: () => cams.first);
      final ctrl = CameraController(back, ResolutionPreset.veryHigh, enableAudio: false);
      await ctrl.initialize();
      if (!mounted) {
        await ctrl.dispose();
        return;
      }
      setState(() => _ctrl = ctrl);
    } catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  @override
  void dispose() {
    unawaited(_ctrl?.dispose());
    super.dispose();
  }

  Future<void> _shoot() async {
    final ctrl = _ctrl;
    if (ctrl == null || _shooting) return;
    setState(() => _shooting = true);
    try {
      final takenAt = DateTime.now();
      final x = await ctrl.takePicture();
      if (!mounted) return;
      final photo = await storeCapture(x.path, Services.of(context).evidenceDir, takenAt);
      if (mounted) Navigator.pop(context, photo);
    } catch (e) {
      if (mounted) {
        showSnack(context, errorText(context, e));
        setState(() => _shooting = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final ctrl = _ctrl;
    return Scaffold(
      backgroundColor: Colors.black,
      appBar: AppBar(backgroundColor: Colors.black, foregroundColor: Colors.white, title: Text(t.takePhoto)),
      body: Center(
        child: _error != null
            ? Text('${t.cameraError}: $_error', style: const TextStyle(color: Colors.white))
            : ctrl == null
                ? const CircularProgressIndicator()
                : CameraPreview(ctrl),
      ),
      floatingActionButtonLocation: FloatingActionButtonLocation.centerFloat,
      floatingActionButton: ctrl == null
          ? null
          : FloatingActionButton.large(
              onPressed: _shooting ? null : _shoot,
              child: _shooting ? const CircularProgressIndicator() : const Icon(Icons.camera_alt),
            ),
    );
  }
}
