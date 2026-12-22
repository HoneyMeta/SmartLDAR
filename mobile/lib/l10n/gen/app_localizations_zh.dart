// ignore: unused_import
import 'package:intl/intl.dart' as intl;
import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Chinese (`zh`).
class L10nZh extends L10n {
  L10nZh([String locale = 'zh']) : super(locale);

  @override
  String get appName => '蜂元智能LDAR';

  @override
  String get loginSubtitle => '泄漏检测与修复 · 现场终端';

  @override
  String get sessionExpired => '登录已过期，请重新登录';

  @override
  String get serverUrl => '服务器地址';

  @override
  String get username => '用户名';

  @override
  String get password => '密码';

  @override
  String get login => '登录';

  @override
  String get serverRequired => '请填写服务器地址';

  @override
  String get credentialsRequired => '请填写用户名和密码';

  @override
  String get errNetwork => '网络不可用，请稍后再试';

  @override
  String get errForbidden => '没有权限';

  @override
  String get cancel => '取消';

  @override
  String get ok => '确定';

  @override
  String get tabTasks => '检测任务';

  @override
  String get tabRepairs => '维修';

  @override
  String get tabQc => '质控';

  @override
  String get tabUploads => '上传';

  @override
  String get settings => '设置';

  @override
  String get instrument => '仪器';

  @override
  String get mustChangePassword => '初始密码尚未修改，请在网页端修改密码';

  @override
  String get deviceRegistered => '本机已登记';

  @override
  String get deviceRegisterUnsupported => '服务器暂不支持设备登记，记录将不签名上传';

  @override
  String get logout => '退出登录';

  @override
  String logoutPending(int count) {
    return '还有 $count 条记录未上传。退出后它们保留在本机，下次以该账号登录时继续上传。确定退出？';
  }

  @override
  String get logoutConfirm => '确定退出登录？';

  @override
  String get account => '账号';

  @override
  String get deviceSection => '设备';

  @override
  String get deviceId => '设备编号';

  @override
  String get deviceNotRegistered => '本机尚未登记';

  @override
  String get deviceSignHint => '检测记录用本机密钥签名，私钥只保存在本机安全存储中';

  @override
  String get register => '登记';

  @override
  String othersPending(int count) {
    return '本机还有其他账号的 $count 条记录待上传';
  }

  @override
  String get about => '关于';

  @override
  String get licenseNote => '开源软件，遵循 AGPL-3.0 许可证';

  @override
  String get connected => '已连接';

  @override
  String get connecting => '连接中';

  @override
  String get disconnected => '未连接';

  @override
  String get noInstrument => '未连接仪器';

  @override
  String driverName(String kind) {
    String _temp0 = intl.Intl.selectLogic(kind, {
      'expec3100': 'EXPEC 3100',
      'thb8021': 'THB8021',
      'tva2020': 'TVA2020',
      'phx42': 'phx42',
      'simulated': '模拟仪器',
      'other': '仪器',
    });
    return '$_temp0';
  }

  @override
  String get ignite => '点火';

  @override
  String get igniteOk => '点火成功';

  @override
  String get igniteFailed => '点火失败';

  @override
  String get pumpOn => '开泵';

  @override
  String get pumpOff => '关泵';

  @override
  String get disconnect => '断开';

  @override
  String get detectorFid => 'FID';

  @override
  String get detectorPid => 'PID';

  @override
  String get detectorBoth => 'FID+PID';

  @override
  String get connectExpec => '连接 EXPEC 3100';

  @override
  String get expecHint => '先在系统设置中连接仪器的 WiFi 热点（名称为仪器编号）';

  @override
  String get connect => '连接';

  @override
  String get connectThb => '连接 THB8021';

  @override
  String get scan => '扫描';

  @override
  String get thbHint => '打开仪器蓝牙后点击扫描';

  @override
  String get scanning => '正在扫描…';

  @override
  String get connectSpp => '连接 TVA2020 / phx42（经典蓝牙）';

  @override
  String get pairedDevices => '已配对设备';

  @override
  String get sppHint => '先在手机蓝牙设置里与仪器配对（TVA2020 配对码 0000），再点“已配对设备”';

  @override
  String get sppNone => '没有已配对的 TVA2020 或 phx42';

  @override
  String get simulator => '模拟仪器';

  @override
  String get simulatorHint => '用于培训和演示，读数不是真实测量';

  @override
  String get blePermissionDenied => '未获得蓝牙权限';

  @override
  String get flameoutShort => '熄火';

  @override
  String get noTasks => '暂无检测任务';

  @override
  String get redownload => '重新下载';

  @override
  String taskProgress(int done, int total) {
    return '已测 $done/$total';
  }

  @override
  String dueOn(String date) {
    return '截止 $date';
  }

  @override
  String get notDownloaded => '未下载';

  @override
  String downloadedAt(String time) {
    return '已下载 $time';
  }

  @override
  String get taskGone => '任务已撤销';

  @override
  String get downloading => '下载中';

  @override
  String get downloadingBundle => '正在下载任务包…';

  @override
  String downloadingPhotos(int done, int total) {
    return '正在下载照片 $done/$total';
  }

  @override
  String get downloadFailed => '下载失败';

  @override
  String get groupPhotos => '群组照片';

  @override
  String get allDone => '本任务所有点位已检测';

  @override
  String get noPoints => '没有符合条件的点位';

  @override
  String get filterAll => '全部';

  @override
  String get filterTodo => '待测';

  @override
  String get filterLeak => '泄漏';

  @override
  String get filterInaccessible => '不可达';

  @override
  String get statusPendingUpload => '待上传';

  @override
  String get statusRejected => '被拒收';

  @override
  String get leak => '泄漏';

  @override
  String get statusMeasured => '已测';

  @override
  String get statusTodo => '待测';

  @override
  String component(String value) {
    String _temp0 = intl.Intl.selectLogic(value, {
      'pump': '泵',
      'compressor': '压缩机',
      'agitator': '搅拌器',
      'valve': '阀门',
      'relief': '泄压设备',
      'sampling': '取样连接系统',
      'open_ended': '开口阀或开口管线',
      'flange': '法兰',
      'connector': '连接件',
      'other': '其他',
    });
    return '$_temp0';
  }

  @override
  String medium(String value) {
    String _temp0 = intl.Intl.selectLogic(value, {
      'gas': '气体',
      'light_liquid': '轻液',
      'heavy_liquid': '重液',
      'other': '未知',
    });
    return '$_temp0';
  }

  @override
  String get inaccessible => '不可达';

  @override
  String get noPhoto => '无照片';

  @override
  String get takePhoto => '拍照';

  @override
  String get cameraError => '相机不可用';

  @override
  String get retest => '复测';

  @override
  String pointNo(int n) {
    return '第 $n 点';
  }

  @override
  String get dwellRunning => '正在检测，请先结束';

  @override
  String get back => '返回';

  @override
  String get nextPoint => '下一点';

  @override
  String get save => '保存';

  @override
  String get chooseVisual => '请选择目视检查结果';

  @override
  String get needDwell => '请先完成检测';

  @override
  String get chooseInstrument => '请选择仪器';

  @override
  String get needReading => '请填写读数';

  @override
  String get badNumber => '数字格式不正确';

  @override
  String get badDilution => '稀释倍数须不小于 1';

  @override
  String get visualDetection => '目视检查';

  @override
  String get visualHint => '不可达点按 HJ 1230 做目视检查；有泄漏迹象时记为泄漏';

  @override
  String get visualNoLeak => '无泄漏迹象';

  @override
  String get visualLeak => '有泄漏迹象';

  @override
  String get instrumentDetection => '仪器检测';

  @override
  String get noInstruments => '没有可用的仪器，请刷新';

  @override
  String get noLiveInstrument => '未连接仪器，可手工录入读数';

  @override
  String dwellElapsed(String seconds) {
    return '已停留 $seconds 秒';
  }

  @override
  String dwellRemaining(int seconds) {
    return '至少还需 $seconds 秒';
  }

  @override
  String dwellMax(String value) {
    return '最大值 $value μmol/mol';
  }

  @override
  String get flameoutWarning => '检测中仪器熄火，本次读数无效，请重新点火后重测';

  @override
  String get stopDwell => '结束检测';

  @override
  String startDwell(String seconds) {
    return '开始检测（至少 $seconds 秒）';
  }

  @override
  String dwellDone(String time, int seconds) {
    return '$time 起，停留 $seconds 秒';
  }

  @override
  String dwellResult(String value, int count) {
    return '最大值 $value μmol/mol（$count 个读数）';
  }

  @override
  String get noDirectReading => '没有有效读数';

  @override
  String get redoDwell => '重测';

  @override
  String get manualEntry => '手工录入';

  @override
  String get manualEntryHint => '仪器无法连接时手工录入读数，记录标记为手工来源';

  @override
  String get readingManual => '读数';

  @override
  String get background => '背景值';

  @override
  String get dilution => '稀释倍数';

  @override
  String get evidence => '现场照片';

  @override
  String get retakePhoto => '重拍';

  @override
  String get note => '备注';

  @override
  String get location => '位置';

  @override
  String get componentLabel => '类型';

  @override
  String get material => '材质';

  @override
  String get size => '尺寸';

  @override
  String get groupLabel => '群组';

  @override
  String get accessibility => '可达性';

  @override
  String get thresholdLabel => '泄漏阈值';

  @override
  String thresholdHint(String value, String ref) {
    return '净检测值 ≥ $value μmol/mol 判为泄漏（$ref）';
  }

  @override
  String get lastDetection => '上次检测';

  @override
  String get noLeak => '未泄漏';

  @override
  String get savedPending => '已保存，等待上传';

  @override
  String get savedPendingHint => '记录已保存在本机，联网后自动上传，服务器的判定结果会显示在这里';

  @override
  String get verdictLeak => '判定：泄漏';

  @override
  String get verdictNoLeak => '判定：未泄漏';

  @override
  String get sv => '净检测值';

  @override
  String get ruleRef => '依据';

  @override
  String get repairOpened => '已生成维修单';

  @override
  String get duplicateNote => '该记录此前已上传（重复提交）';

  @override
  String repairStatus(String status) {
    String _temp0 = intl.Intl.selectLogic(status, {
      'open': '待维修',
      'attempted': '已维修待复测',
      'delayed': '延迟修复',
      'repaired': '已修复',
      'closed': '已关闭',
      'other': '未知',
    });
    return '$_temp0';
  }

  @override
  String get offlineCached => '离线，显示的是缓存数据';

  @override
  String get noRepairs => '暂无待维修项';

  @override
  String foundAt(String time) {
    return '发现 $time';
  }

  @override
  String repairDue(String time) {
    return '修复期限 $time';
  }

  @override
  String get overdue => '已超期';

  @override
  String get repairDetail => '维修详情';

  @override
  String get statusLabel => '状态';

  @override
  String get unit => '装置';

  @override
  String get foundAtLabel => '发现时间';

  @override
  String get firstAttemptDue => '首次维修期限';

  @override
  String get repairDueLabel => '修复期限';

  @override
  String get leakRecord => '泄漏记录';

  @override
  String get delay => '延迟修复';

  @override
  String get addRepairAction => '记录维修';

  @override
  String get repairActions => '维修记录';

  @override
  String get none => '无';

  @override
  String get substantive => '实质性维修';

  @override
  String get retests => '复测记录';

  @override
  String get methodTighten => '紧固';

  @override
  String get methodGasket => '更换垫片';

  @override
  String get methodPacking => '更换填料';

  @override
  String get methodSealant => '注胶堵漏';

  @override
  String get methodReplace => '更换部件';

  @override
  String get needMethod => '请填写维修方法';

  @override
  String get repairTime => '维修时间';

  @override
  String get change => '修改';

  @override
  String get repairMethod => '维修方法';

  @override
  String get substantiveHint => '实质性维修后须复测（HJ 1230）';

  @override
  String get doneBy => '维修人';

  @override
  String get zeroSpanCheck => '零点与示值误差检查';

  @override
  String get zeroSpanHint => '检测前用零气和标准气核查仪器';

  @override
  String get backgroundRecord => '背景值测定';

  @override
  String get backgroundHint => '不少于 5 个位置的环境背景值';

  @override
  String get recentQc => '最近记录';

  @override
  String get passed => '合格';

  @override
  String get failed => '不合格';

  @override
  String get zero => '零点';

  @override
  String get spanError => '示值误差';

  @override
  String get uploaded => '已上传';

  @override
  String get backgroundValue => '背景值';

  @override
  String get refresh => '刷新';

  @override
  String get noLiveReading => '没有实时读数';

  @override
  String get badSpan => '请填写零点读数、标准气浓度和读数';

  @override
  String get enterpriseOptional => '企业（可选）';

  @override
  String get zeroReading => '零气读数';

  @override
  String get readLive => '读取实时值';

  @override
  String get spans => '标准气';

  @override
  String get gasPpm => '标准气浓度 μmol/mol';

  @override
  String get reading => '读数';

  @override
  String get zeroSpanLimits =>
      '由服务器判定：零点不超过 ±10 μmol/mol，示值误差不大于 ±10%（HJ 1230 6.1.4）';

  @override
  String get chooseUnit => '请选择装置';

  @override
  String get needFiveValues => '至少需要 5 个背景值';

  @override
  String get noUnits => '下载检测任务后可选择其装置';

  @override
  String get backgroundValues => '背景值读数';

  @override
  String get capture => '采集';

  @override
  String pointN(int n) {
    return '位置 $n';
  }

  @override
  String get addValue => '增加读数';

  @override
  String meanValue(String value) {
    return '平均值 $value μmol/mol';
  }

  @override
  String get allUploaded => '全部已上传';

  @override
  String pendingCount(int count) {
    return '$count 条待上传';
  }

  @override
  String get uploadHint => '联网后自动上传';

  @override
  String lastUpload(String time) {
    return '上次上传 $time';
  }

  @override
  String get uploadNow => '立即上传';

  @override
  String rejectedTitle(int count) {
    return '待处理（$count）';
  }

  @override
  String get rejectedHint => '服务器拒收了以下记录，不会自动重试。请核对原因，必要时重新检测或联系管理员。';

  @override
  String get waitingTitle => '等待上传';

  @override
  String get kindFile => '照片';

  @override
  String get kindDetection => '检测记录';

  @override
  String get kindRepairAction => '维修记录';

  @override
  String get kindGroupPhoto => '群组照片';

  @override
  String get kindMarking => '点位标注';

  @override
  String attempts(int count) {
    return '已尝试 $count 次';
  }

  @override
  String get dismiss => '知道了';

  @override
  String get dismissConfirm => '从待处理列表中移除这条记录？本机已保存的数据不受影响。';

  @override
  String get noGroups => '本任务没有群组';

  @override
  String pointCount(int count) {
    return '$count 个点';
  }

  @override
  String photoVersion(int version) {
    return '照片 v$version';
  }

  @override
  String get retry => '重试';

  @override
  String get photoVersions => '照片版本';

  @override
  String get confirmMarking => '标注确认';

  @override
  String get markingHint => '在当前总览照片上核对点位位置：选中点位后点击照片放置。新增点位请在网页端标注。';

  @override
  String get newGroupPhoto => '新照片';

  @override
  String get photoQueued => '照片已保存，等待上传';

  @override
  String get photoDetail => '局部';

  @override
  String get photoOverview => '总览';

  @override
  String get photoActive => '当前';

  @override
  String get photoRetired => '历史';

  @override
  String get overviewHint => '总览照片会替换当前照片，上传后请重新确认点位位置';

  @override
  String get detailHint => '局部照片作为补充，不替换总览照片';

  @override
  String get scopeNote => '拍摄范围说明';

  @override
  String get selectPointFirst => '请先选择一个点位';

  @override
  String get discardChanges => '放弃修改？';

  @override
  String get discardChangesHint => '已移动的点位尚未保存';

  @override
  String saveCount(int count) {
    return '保存（$count）';
  }

  @override
  String tapToPlace(String code) {
    return '点击照片放置 $code';
  }
}
