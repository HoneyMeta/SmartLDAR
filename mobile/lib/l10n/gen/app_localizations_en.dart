// ignore: unused_import
import 'package:intl/intl.dart' as intl;
import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class L10nEn extends L10n {
  L10nEn([String locale = 'en']) : super(locale);

  @override
  String get appName => 'SmartLDAR';

  @override
  String get loginSubtitle => 'Leak detection and repair · field app';

  @override
  String get sessionExpired => 'Session expired, please sign in again';

  @override
  String get serverUrl => 'Server URL';

  @override
  String get username => 'Username';

  @override
  String get password => 'Password';

  @override
  String get login => 'Sign in';

  @override
  String get serverRequired => 'Enter the server URL';

  @override
  String get credentialsRequired => 'Enter username and password';

  @override
  String get errNetwork => 'Network unavailable, try again later';

  @override
  String get errForbidden => 'Not permitted';

  @override
  String get cancel => 'Cancel';

  @override
  String get ok => 'OK';

  @override
  String get tabTasks => 'Tasks';

  @override
  String get tabRepairs => 'Repairs';

  @override
  String get tabQc => 'QC';

  @override
  String get tabUploads => 'Uploads';

  @override
  String get settings => 'Settings';

  @override
  String get instrument => 'Instrument';

  @override
  String get mustChangePassword =>
      'Please change your initial password on the web';

  @override
  String get deviceRegistered => 'Device registered';

  @override
  String get deviceRegisterUnsupported =>
      'The server does not support device registration; records are uploaded unsigned';

  @override
  String get logout => 'Sign out';

  @override
  String logoutPending(int count) {
    return '$count records are not uploaded yet. They stay on this phone and upload when this account signs in again. Sign out?';
  }

  @override
  String get logoutConfirm => 'Sign out?';

  @override
  String get account => 'Account';

  @override
  String get deviceSection => 'Device';

  @override
  String get deviceId => 'Device ID';

  @override
  String get deviceNotRegistered => 'Device not registered';

  @override
  String get deviceSignHint =>
      'Detection records are signed with this phone\'s key; the private key stays in secure storage';

  @override
  String get register => 'Register';

  @override
  String othersPending(int count) {
    return '$count records of other accounts are waiting on this phone';
  }

  @override
  String get about => 'About';

  @override
  String get licenseNote => 'Open source under the AGPL-3.0 license';

  @override
  String get connected => 'Connected';

  @override
  String get connecting => 'Connecting';

  @override
  String get disconnected => 'Disconnected';

  @override
  String get noInstrument => 'No instrument';

  @override
  String driverName(String kind) {
    String _temp0 = intl.Intl.selectLogic(kind, {
      'expec3100': 'EXPEC 3100',
      'thb8021': 'THB8021',
      'tva2020': 'TVA2020',
      'phx42': 'phx42',
      'simulated': 'Simulator',
      'other': 'Instrument',
    });
    return '$_temp0';
  }

  @override
  String get ignite => 'Ignite';

  @override
  String get igniteOk => 'Ignited';

  @override
  String get igniteFailed => 'Ignition failed';

  @override
  String get pumpOn => 'Pump on';

  @override
  String get pumpOff => 'Pump off';

  @override
  String get disconnect => 'Disconnect';

  @override
  String get detectorFid => 'FID';

  @override
  String get detectorPid => 'PID';

  @override
  String get detectorBoth => 'FID+PID';

  @override
  String get connectExpec => 'Connect EXPEC 3100';

  @override
  String get expecHint =>
      'First join the instrument\'s WiFi hotspot (named after the instrument code) in system settings';

  @override
  String get connect => 'Connect';

  @override
  String get connectThb => 'Connect THB8021';

  @override
  String get scan => 'Scan';

  @override
  String get thbHint => 'Turn on the instrument\'s Bluetooth and tap Scan';

  @override
  String get scanning => 'Scanning…';

  @override
  String get connectSpp => 'Connect TVA2020 / phx42 (classic Bluetooth)';

  @override
  String get pairedDevices => 'Paired devices';

  @override
  String get sppHint =>
      'Pair the instrument in the phone\'s Bluetooth settings first (TVA2020 passkey 0000), then tap Paired devices';

  @override
  String get sppNone => 'No paired TVA2020 or phx42';

  @override
  String get simulator => 'Simulator';

  @override
  String get simulatorHint =>
      'For training and demos; readings are not real measurements';

  @override
  String get blePermissionDenied => 'Bluetooth permission denied';

  @override
  String get flameoutShort => 'Flame out';

  @override
  String get noTasks => 'No tasks';

  @override
  String get redownload => 'Download again';

  @override
  String taskProgress(int done, int total) {
    return 'Done $done/$total';
  }

  @override
  String dueOn(String date) {
    return 'Due $date';
  }

  @override
  String get notDownloaded => 'Not downloaded';

  @override
  String downloadedAt(String time) {
    return 'Downloaded $time';
  }

  @override
  String get taskGone => 'Task withdrawn';

  @override
  String get downloading => 'Downloading';

  @override
  String get downloadingBundle => 'Downloading task bundle…';

  @override
  String downloadingPhotos(int done, int total) {
    return 'Downloading photos $done/$total';
  }

  @override
  String get downloadFailed => 'Download failed';

  @override
  String get groupPhotos => 'Group photos';

  @override
  String get allDone => 'All points of this task are done';

  @override
  String get noPoints => 'No points';

  @override
  String get filterAll => 'All';

  @override
  String get filterTodo => 'To do';

  @override
  String get filterLeak => 'Leaks';

  @override
  String get filterInaccessible => 'Inaccessible';

  @override
  String get statusPendingUpload => 'Pending upload';

  @override
  String get statusRejected => 'Rejected';

  @override
  String get leak => 'Leak';

  @override
  String get statusMeasured => 'Measured';

  @override
  String get statusTodo => 'To do';

  @override
  String component(String value) {
    String _temp0 = intl.Intl.selectLogic(value, {
      'pump': 'Pump',
      'compressor': 'Compressor',
      'agitator': 'Agitator',
      'valve': 'Valve',
      'relief': 'Pressure relief',
      'sampling': 'Sampling connection',
      'open_ended': 'Open-ended line',
      'flange': 'Flange',
      'connector': 'Connector',
      'other': 'Other',
    });
    return '$_temp0';
  }

  @override
  String medium(String value) {
    String _temp0 = intl.Intl.selectLogic(value, {
      'gas': 'Gas',
      'light_liquid': 'Light liquid',
      'heavy_liquid': 'Heavy liquid',
      'other': 'Unknown',
    });
    return '$_temp0';
  }

  @override
  String get inaccessible => 'Inaccessible';

  @override
  String get noPhoto => 'No photo';

  @override
  String get takePhoto => 'Take photo';

  @override
  String get cameraError => 'Camera unavailable';

  @override
  String get retest => 'Retest';

  @override
  String pointNo(int n) {
    return 'Point $n';
  }

  @override
  String get dwellRunning => 'Measurement running, stop it first';

  @override
  String get back => 'Back';

  @override
  String get nextPoint => 'Next point';

  @override
  String get save => 'Save';

  @override
  String get chooseVisual => 'Choose the visual result';

  @override
  String get needDwell => 'Complete a measurement first';

  @override
  String get chooseInstrument => 'Choose an instrument';

  @override
  String get needReading => 'Enter the reading';

  @override
  String get badNumber => 'Invalid number';

  @override
  String get badDilution => 'Dilution must be at least 1';

  @override
  String get visualDetection => 'Visual inspection';

  @override
  String get visualHint =>
      'Inaccessible points are inspected visually (HJ 1230); record a leak if there are signs of one';

  @override
  String get visualNoLeak => 'No sign of leak';

  @override
  String get visualLeak => 'Signs of leak';

  @override
  String get instrumentDetection => 'Instrument measurement';

  @override
  String get noInstruments => 'No instruments, refresh';

  @override
  String get noLiveInstrument =>
      'No instrument connected; you can enter the reading manually';

  @override
  String dwellElapsed(String seconds) {
    return '$seconds s elapsed';
  }

  @override
  String dwellRemaining(int seconds) {
    return 'At least $seconds s more';
  }

  @override
  String dwellMax(String value) {
    return 'Max $value μmol/mol';
  }

  @override
  String get flameoutWarning =>
      'The instrument flamed out during the measurement; re-ignite and measure again';

  @override
  String get stopDwell => 'Stop';

  @override
  String startDwell(String seconds) {
    return 'Start (at least $seconds s)';
  }

  @override
  String dwellDone(String time, int seconds) {
    return 'From $time, $seconds s';
  }

  @override
  String dwellResult(String value, int count) {
    return 'Max $value μmol/mol ($count readings)';
  }

  @override
  String get noDirectReading => 'No valid readings';

  @override
  String get redoDwell => 'Measure again';

  @override
  String get manualEntry => 'Manual entry';

  @override
  String get manualEntryHint =>
      'If the instrument cannot connect, enter the reading by hand; the record is marked as manual';

  @override
  String get readingManual => 'Reading';

  @override
  String get background => 'Background';

  @override
  String get dilution => 'Dilution';

  @override
  String get evidence => 'Evidence photo';

  @override
  String get retakePhoto => 'Retake';

  @override
  String get note => 'Note';

  @override
  String get location => 'Location';

  @override
  String get componentLabel => 'Type';

  @override
  String get material => 'Material';

  @override
  String get size => 'Size';

  @override
  String get groupLabel => 'Group';

  @override
  String get accessibility => 'Accessibility';

  @override
  String get thresholdLabel => 'Leak threshold';

  @override
  String thresholdHint(String value, String ref) {
    return 'Leak if the net value ≥ $value μmol/mol ($ref)';
  }

  @override
  String get lastDetection => 'Last detection';

  @override
  String get noLeak => 'No leak';

  @override
  String get savedPending => 'Saved, waiting to upload';

  @override
  String get savedPendingHint =>
      'The record is saved on this phone and uploads automatically; the server\'s verdict appears here';

  @override
  String get verdictLeak => 'Verdict: leak';

  @override
  String get verdictNoLeak => 'Verdict: no leak';

  @override
  String get sv => 'Net value';

  @override
  String get ruleRef => 'Rule';

  @override
  String get repairOpened => 'Repair opened';

  @override
  String get duplicateNote => 'Already uploaded (duplicate)';

  @override
  String repairStatus(String status) {
    String _temp0 = intl.Intl.selectLogic(status, {
      'open': 'Open',
      'attempted': 'Attempted',
      'delayed': 'Delayed',
      'repaired': 'Repaired',
      'closed': 'Closed',
      'other': 'Unknown',
    });
    return '$_temp0';
  }

  @override
  String get offlineCached => 'Offline, showing cached data';

  @override
  String get noRepairs => 'No open repairs';

  @override
  String foundAt(String time) {
    return 'Found $time';
  }

  @override
  String repairDue(String time) {
    return 'Due $time';
  }

  @override
  String get overdue => 'Overdue';

  @override
  String get repairDetail => 'Repair';

  @override
  String get statusLabel => 'Status';

  @override
  String get unit => 'Unit';

  @override
  String get foundAtLabel => 'Found at';

  @override
  String get firstAttemptDue => 'First attempt due';

  @override
  String get repairDueLabel => 'Repair due';

  @override
  String get leakRecord => 'Leak record';

  @override
  String get delay => 'Delay';

  @override
  String get addRepairAction => 'Add repair action';

  @override
  String get repairActions => 'Repair actions';

  @override
  String get none => 'None';

  @override
  String get substantive => 'Substantive repair';

  @override
  String get retests => 'Retests';

  @override
  String get methodTighten => 'Tighten';

  @override
  String get methodGasket => 'Replace gasket';

  @override
  String get methodPacking => 'Replace packing';

  @override
  String get methodSealant => 'Sealant injection';

  @override
  String get methodReplace => 'Replace part';

  @override
  String get needMethod => 'Enter the repair method';

  @override
  String get repairTime => 'Repair time';

  @override
  String get change => 'Change';

  @override
  String get repairMethod => 'Method';

  @override
  String get substantiveHint =>
      'A substantive repair must be retested (HJ 1230)';

  @override
  String get doneBy => 'Done by';

  @override
  String get zeroSpanCheck => 'Zero and span check';

  @override
  String get zeroSpanHint =>
      'Check the instrument with zero and span gas before detection';

  @override
  String get backgroundRecord => 'Background reading';

  @override
  String get backgroundHint => 'Ambient background at 5 or more locations';

  @override
  String get recentQc => 'Recent records';

  @override
  String get passed => 'Passed';

  @override
  String get failed => 'Failed';

  @override
  String get zero => 'Zero';

  @override
  String get spanError => 'Span error';

  @override
  String get uploaded => 'Uploaded';

  @override
  String get backgroundValue => 'Background';

  @override
  String get refresh => 'Refresh';

  @override
  String get noLiveReading => 'No live reading';

  @override
  String get badSpan => 'Enter the zero reading, span gas and reading';

  @override
  String get enterpriseOptional => 'Enterprise (optional)';

  @override
  String get zeroReading => 'Zero gas reading';

  @override
  String get readLive => 'Use live reading';

  @override
  String get spans => 'Span gas';

  @override
  String get gasPpm => 'Span gas μmol/mol';

  @override
  String get reading => 'Reading';

  @override
  String get zeroSpanLimits =>
      'Judged by the server: zero within ±10 μmol/mol, span error within ±10% (HJ 1230 6.1.4)';

  @override
  String get chooseUnit => 'Choose a unit';

  @override
  String get needFiveValues => 'At least 5 values are needed';

  @override
  String get noUnits => 'Download a task to choose its unit';

  @override
  String get backgroundValues => 'Readings';

  @override
  String get capture => 'Capture';

  @override
  String pointN(int n) {
    return 'Location $n';
  }

  @override
  String get addValue => 'Add reading';

  @override
  String meanValue(String value) {
    return 'Mean $value μmol/mol';
  }

  @override
  String get allUploaded => 'Everything uploaded';

  @override
  String pendingCount(int count) {
    return '$count waiting';
  }

  @override
  String get uploadHint => 'Uploads automatically when online';

  @override
  String lastUpload(String time) {
    return 'Last upload $time';
  }

  @override
  String get uploadNow => 'Upload now';

  @override
  String rejectedTitle(int count) {
    return 'Needs attention ($count)';
  }

  @override
  String get rejectedHint =>
      'The server refused these records and they are not retried. Check the reason, measure again if needed, or contact an administrator.';

  @override
  String get waitingTitle => 'Waiting';

  @override
  String get kindFile => 'Photo';

  @override
  String get kindDetection => 'Detection';

  @override
  String get kindRepairAction => 'Repair action';

  @override
  String get kindGroupPhoto => 'Group photo';

  @override
  String get kindMarking => 'Point positions';

  @override
  String attempts(int count) {
    return '$count attempts';
  }

  @override
  String get dismiss => 'Dismiss';

  @override
  String get dismissConfirm =>
      'Remove this item from the list? Data saved on this phone is kept.';

  @override
  String get noGroups => 'No groups in this task';

  @override
  String pointCount(int count) {
    return '$count points';
  }

  @override
  String photoVersion(int version) {
    return 'Photo v$version';
  }

  @override
  String get retry => 'Retry';

  @override
  String get photoVersions => 'Photo versions';

  @override
  String get confirmMarking => 'Confirm positions';

  @override
  String get markingHint =>
      'Check point positions on the current overview photo: select a point, then tap the photo. Add new points on the web.';

  @override
  String get newGroupPhoto => 'New photo';

  @override
  String get photoQueued => 'Photo saved, waiting to upload';

  @override
  String get photoDetail => 'Detail';

  @override
  String get photoOverview => 'Overview';

  @override
  String get photoActive => 'Current';

  @override
  String get photoRetired => 'Retired';

  @override
  String get overviewHint =>
      'An overview photo replaces the current one; confirm point positions after it uploads';

  @override
  String get detailHint => 'A detail photo is kept alongside the overview';

  @override
  String get scopeNote => 'Scope note';

  @override
  String get selectPointFirst => 'Select a point first';

  @override
  String get discardChanges => 'Discard changes?';

  @override
  String get discardChangesHint => 'Moved points are not saved';

  @override
  String saveCount(int count) {
    return 'Save ($count)';
  }

  @override
  String tapToPlace(String code) {
    return 'Tap the photo to place $code';
  }
}
