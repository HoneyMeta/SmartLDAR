import 'dart:async';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:path/path.dart' as p;
import 'package:path_provider/path_provider.dart';

import '../core/api.dart';
import '../core/device_key.dart';
import '../core/platform.dart';
import '../core/secret_store.dart';
import '../data/db.dart';
import '../instruments/hub.dart';
import '../sync/bundle_sync.dart';
import '../sync/photo_cache.dart';
import '../sync/recorder.dart';
import '../sync/upload_queue.dart';
import 'session.dart';

class _SessionAuth implements QueueAuth {
  _SessionAuth(this.session);

  final Session session;

  @override
  String? get currentUserId => session.user?.id;

  @override
  DeviceIdentity? get device => session.device;

  @override
  Future<bool> ensureDeviceRegistered() => session.registerDevice();

  @override
  Future<void> forgetDeviceRegistration() => session.forgetDeviceRegistration();
}

/// Everything the pages share. Created once in main().
class AppServices {
  AppServices._({
    required this.dataDir,
    required this.db,
    required this.api,
    required this.session,
    required this.queue,
    required this.photos,
    required this.bundles,
    required this.recorder,
    required this.hub,
  });

  final Directory dataDir;
  final AppDatabase db;
  final ApiClient api;
  final Session session;
  final UploadQueue queue;
  final PhotoCache photos;
  final BundleSync bundles;
  final Recorder recorder;
  final InstrumentHub hub;
  StreamSubscription<bool>? _net;
  Timer? _tick;

  Directory get evidenceDir => Directory(p.join(dataDir.path, 'evidence'));

  static Future<AppServices> create() async {
    final dir = await getApplicationSupportDirectory();
    final db = AppDatabase.open();
    final api = ApiClient();
    final session = Session(db: db, secrets: PlatformSecretStore(), api: api, deviceName: await PlatformInfo.deviceName());
    await session.restore();
    final queue = UploadQueue(db: db, api: api, auth: _SessionAuth(session));
    final photos = PhotoCache(Directory(p.join(dir.path, 'photos')), api);
    final s = AppServices._(
      dataDir: dir,
      db: db,
      api: api,
      session: session,
      queue: queue,
      photos: photos,
      bundles: BundleSync(db, api, photos),
      recorder: Recorder(db, queue),
      hub: InstrumentHub(),
    );
    s._start();
    return s;
  }

  void _start() {
    // Uploads resume when the network comes back (e.g. after leaving the instrument's WiFi),
    // when someone logs in, and every two minutes as a safety net.
    _net = PlatformInfo.networkChanges().listen((up) {
      if (up) unawaited(queue.kick());
    });
    session.addListener(() {
      if (session.loggedIn) unawaited(queue.kick());
    });
    _tick = Timer.periodic(const Duration(minutes: 2), (_) => unawaited(queue.run()));
    if (session.loggedIn) unawaited(queue.kick());
  }

  Future<void> close() async {
    await _net?.cancel();
    _tick?.cancel();
    await hub.release();
    await db.close();
  }
}

/// Makes [AppServices] reachable from any widget.
class Services extends InheritedWidget {
  const Services({super.key, required this.services, required super.child});

  final AppServices services;

  static AppServices of(BuildContext context) => context.dependOnInheritedWidgetOfExactType<Services>()!.services;

  @override
  bool updateShouldNotify(Services oldWidget) => !identical(services, oldWidget.services);
}
