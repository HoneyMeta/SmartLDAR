import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/intl.dart' as intl;

import 'app_localizations_en.dart';
import 'app_localizations_zh.dart';

// ignore_for_file: type=lint

/// Callers can lookup localized strings with an instance of L10n
/// returned by `L10n.of(context)`.
///
/// Applications need to include `L10n.delegate()` in their app's
/// `localizationDelegates` list, and the locales they support in the app's
/// `supportedLocales` list. For example:
///
/// ```dart
/// import 'gen/app_localizations.dart';
///
/// return MaterialApp(
///   localizationsDelegates: L10n.localizationsDelegates,
///   supportedLocales: L10n.supportedLocales,
///   home: MyApplicationHome(),
/// );
/// ```
///
/// ## Update pubspec.yaml
///
/// Please make sure to update your pubspec.yaml to include the following
/// packages:
///
/// ```yaml
/// dependencies:
///   # Internationalization support.
///   flutter_localizations:
///     sdk: flutter
///   intl: any # Use the pinned version from flutter_localizations
///
///   # Rest of dependencies
/// ```
///
/// ## iOS Applications
///
/// iOS applications define key application metadata, including supported
/// locales, in an Info.plist file that is built into the application bundle.
/// To configure the locales supported by your app, you’ll need to edit this
/// file.
///
/// First, open your project’s ios/Runner.xcworkspace Xcode workspace file.
/// Then, in the Project Navigator, open the Info.plist file under the Runner
/// project’s Runner folder.
///
/// Next, select the Information Property List item, select Add Item from the
/// Editor menu, then select Localizations from the pop-up menu.
///
/// Select and expand the newly-created Localizations item then, for each
/// locale your application supports, add a new item and select the locale
/// you wish to add from the pop-up menu in the Value field. This list should
/// be consistent with the languages listed in the L10n.supportedLocales
/// property.
abstract class L10n {
  L10n(String locale)
    : localeName = intl.Intl.canonicalizedLocale(locale.toString());

  final String localeName;

  static L10n of(BuildContext context) {
    return Localizations.of<L10n>(context, L10n)!;
  }

  static const LocalizationsDelegate<L10n> delegate = _L10nDelegate();

  /// A list of this localizations delegate along with the default localizations
  /// delegates.
  ///
  /// Returns a list of localizations delegates containing this delegate along with
  /// GlobalMaterialLocalizations.delegate, GlobalCupertinoLocalizations.delegate,
  /// and GlobalWidgetsLocalizations.delegate.
  ///
  /// Additional delegates can be added by appending to this list in
  /// MaterialApp. This list does not have to be used at all if a custom list
  /// of delegates is preferred or required.
  static const List<LocalizationsDelegate<dynamic>> localizationsDelegates =
      <LocalizationsDelegate<dynamic>>[
        delegate,
        GlobalMaterialLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
      ];

  /// A list of this localizations delegate's supported locales.
  static const List<Locale> supportedLocales = <Locale>[
    Locale('en'),
    Locale('zh'),
  ];

  /// No description provided for @appName.
  ///
  /// In zh, this message translates to:
  /// **'蜂元智能LDAR'**
  String get appName;

  /// No description provided for @loginSubtitle.
  ///
  /// In zh, this message translates to:
  /// **'泄漏检测与修复 · 现场终端'**
  String get loginSubtitle;

  /// No description provided for @sessionExpired.
  ///
  /// In zh, this message translates to:
  /// **'登录已过期，请重新登录'**
  String get sessionExpired;

  /// No description provided for @serverUrl.
  ///
  /// In zh, this message translates to:
  /// **'服务器地址'**
  String get serverUrl;

  /// No description provided for @username.
  ///
  /// In zh, this message translates to:
  /// **'用户名'**
  String get username;

  /// No description provided for @password.
  ///
  /// In zh, this message translates to:
  /// **'密码'**
  String get password;

  /// No description provided for @login.
  ///
  /// In zh, this message translates to:
  /// **'登录'**
  String get login;

  /// No description provided for @serverRequired.
  ///
  /// In zh, this message translates to:
  /// **'请填写服务器地址'**
  String get serverRequired;

  /// No description provided for @credentialsRequired.
  ///
  /// In zh, this message translates to:
  /// **'请填写用户名和密码'**
  String get credentialsRequired;

  /// No description provided for @errNetwork.
  ///
  /// In zh, this message translates to:
  /// **'网络不可用，请稍后再试'**
  String get errNetwork;

  /// No description provided for @errForbidden.
  ///
  /// In zh, this message translates to:
  /// **'没有权限'**
  String get errForbidden;

  /// No description provided for @cancel.
  ///
  /// In zh, this message translates to:
  /// **'取消'**
  String get cancel;

  /// No description provided for @ok.
  ///
  /// In zh, this message translates to:
  /// **'确定'**
  String get ok;

  /// No description provided for @tabTasks.
  ///
  /// In zh, this message translates to:
  /// **'检测任务'**
  String get tabTasks;

  /// No description provided for @tabRepairs.
  ///
  /// In zh, this message translates to:
  /// **'维修'**
  String get tabRepairs;

  /// No description provided for @tabQc.
  ///
  /// In zh, this message translates to:
  /// **'质控'**
  String get tabQc;

  /// No description provided for @tabUploads.
  ///
  /// In zh, this message translates to:
  /// **'上传'**
  String get tabUploads;

  /// No description provided for @settings.
  ///
  /// In zh, this message translates to:
  /// **'设置'**
  String get settings;

  /// No description provided for @instrument.
  ///
  /// In zh, this message translates to:
  /// **'仪器'**
  String get instrument;

  /// No description provided for @mustChangePassword.
  ///
  /// In zh, this message translates to:
  /// **'初始密码尚未修改，请在网页端修改密码'**
  String get mustChangePassword;

  /// No description provided for @deviceRegistered.
  ///
  /// In zh, this message translates to:
  /// **'本机已登记'**
  String get deviceRegistered;

  /// No description provided for @deviceRegisterUnsupported.
  ///
  /// In zh, this message translates to:
  /// **'服务器暂不支持设备登记，记录将不签名上传'**
  String get deviceRegisterUnsupported;

  /// No description provided for @logout.
  ///
  /// In zh, this message translates to:
  /// **'退出登录'**
  String get logout;

  /// No description provided for @logoutPending.
  ///
  /// In zh, this message translates to:
  /// **'还有 {count} 条记录未上传。退出后它们保留在本机，下次以该账号登录时继续上传。确定退出？'**
  String logoutPending(int count);

  /// No description provided for @logoutConfirm.
  ///
  /// In zh, this message translates to:
  /// **'确定退出登录？'**
  String get logoutConfirm;

  /// No description provided for @account.
  ///
  /// In zh, this message translates to:
  /// **'账号'**
  String get account;

  /// No description provided for @deviceSection.
  ///
  /// In zh, this message translates to:
  /// **'设备'**
  String get deviceSection;

  /// No description provided for @deviceId.
  ///
  /// In zh, this message translates to:
  /// **'设备编号'**
  String get deviceId;

  /// No description provided for @deviceNotRegistered.
  ///
  /// In zh, this message translates to:
  /// **'本机尚未登记'**
  String get deviceNotRegistered;

  /// No description provided for @deviceSignHint.
  ///
  /// In zh, this message translates to:
  /// **'检测记录用本机密钥签名，私钥只保存在本机安全存储中'**
  String get deviceSignHint;

  /// No description provided for @register.
  ///
  /// In zh, this message translates to:
  /// **'登记'**
  String get register;

  /// No description provided for @othersPending.
  ///
  /// In zh, this message translates to:
  /// **'本机还有其他账号的 {count} 条记录待上传'**
  String othersPending(int count);

  /// No description provided for @about.
  ///
  /// In zh, this message translates to:
  /// **'关于'**
  String get about;

  /// No description provided for @licenseNote.
  ///
  /// In zh, this message translates to:
  /// **'开源软件，遵循 AGPL-3.0 许可证'**
  String get licenseNote;

  /// No description provided for @connected.
  ///
  /// In zh, this message translates to:
  /// **'已连接'**
  String get connected;

  /// No description provided for @connecting.
  ///
  /// In zh, this message translates to:
  /// **'连接中'**
  String get connecting;

  /// No description provided for @disconnected.
  ///
  /// In zh, this message translates to:
  /// **'未连接'**
  String get disconnected;

  /// No description provided for @noInstrument.
  ///
  /// In zh, this message translates to:
  /// **'未连接仪器'**
  String get noInstrument;

  /// No description provided for @driverName.
  ///
  /// In zh, this message translates to:
  /// **'{kind, select, expec3100{EXPEC 3100} thb8021{THB8021} tva2020{TVA2020} phx42{phx42} simulated{模拟仪器} other{仪器}}'**
  String driverName(String kind);

  /// No description provided for @ignite.
  ///
  /// In zh, this message translates to:
  /// **'点火'**
  String get ignite;

  /// No description provided for @igniteOk.
  ///
  /// In zh, this message translates to:
  /// **'点火成功'**
  String get igniteOk;

  /// No description provided for @igniteFailed.
  ///
  /// In zh, this message translates to:
  /// **'点火失败'**
  String get igniteFailed;

  /// No description provided for @pumpOn.
  ///
  /// In zh, this message translates to:
  /// **'开泵'**
  String get pumpOn;

  /// No description provided for @pumpOff.
  ///
  /// In zh, this message translates to:
  /// **'关泵'**
  String get pumpOff;

  /// No description provided for @disconnect.
  ///
  /// In zh, this message translates to:
  /// **'断开'**
  String get disconnect;

  /// No description provided for @detectorFid.
  ///
  /// In zh, this message translates to:
  /// **'FID'**
  String get detectorFid;

  /// No description provided for @detectorPid.
  ///
  /// In zh, this message translates to:
  /// **'PID'**
  String get detectorPid;

  /// No description provided for @detectorBoth.
  ///
  /// In zh, this message translates to:
  /// **'FID+PID'**
  String get detectorBoth;

  /// No description provided for @connectExpec.
  ///
  /// In zh, this message translates to:
  /// **'连接 EXPEC 3100'**
  String get connectExpec;

  /// No description provided for @expecHint.
  ///
  /// In zh, this message translates to:
  /// **'先在系统设置中连接仪器的 WiFi 热点（名称为仪器编号）'**
  String get expecHint;

  /// No description provided for @connect.
  ///
  /// In zh, this message translates to:
  /// **'连接'**
  String get connect;

  /// No description provided for @connectThb.
  ///
  /// In zh, this message translates to:
  /// **'连接 THB8021'**
  String get connectThb;

  /// No description provided for @scan.
  ///
  /// In zh, this message translates to:
  /// **'扫描'**
  String get scan;

  /// No description provided for @thbHint.
  ///
  /// In zh, this message translates to:
  /// **'打开仪器蓝牙后点击扫描'**
  String get thbHint;

  /// No description provided for @scanning.
  ///
  /// In zh, this message translates to:
  /// **'正在扫描…'**
  String get scanning;

  /// No description provided for @connectSpp.
  ///
  /// In zh, this message translates to:
  /// **'连接 TVA2020 / phx42（经典蓝牙）'**
  String get connectSpp;

  /// No description provided for @pairedDevices.
  ///
  /// In zh, this message translates to:
  /// **'已配对设备'**
  String get pairedDevices;

  /// No description provided for @sppHint.
  ///
  /// In zh, this message translates to:
  /// **'先在手机蓝牙设置里与仪器配对（TVA2020 配对码 0000），再点“已配对设备”'**
  String get sppHint;

  /// No description provided for @sppNone.
  ///
  /// In zh, this message translates to:
  /// **'没有已配对的 TVA2020 或 phx42'**
  String get sppNone;

  /// No description provided for @simulator.
  ///
  /// In zh, this message translates to:
  /// **'模拟仪器'**
  String get simulator;

  /// No description provided for @simulatorHint.
  ///
  /// In zh, this message translates to:
  /// **'用于培训和演示，读数不是真实测量'**
  String get simulatorHint;

  /// No description provided for @blePermissionDenied.
  ///
  /// In zh, this message translates to:
  /// **'未获得蓝牙权限'**
  String get blePermissionDenied;

  /// No description provided for @flameoutShort.
  ///
  /// In zh, this message translates to:
  /// **'熄火'**
  String get flameoutShort;

  /// No description provided for @noTasks.
  ///
  /// In zh, this message translates to:
  /// **'暂无检测任务'**
  String get noTasks;

  /// No description provided for @redownload.
  ///
  /// In zh, this message translates to:
  /// **'重新下载'**
  String get redownload;

  /// No description provided for @taskProgress.
  ///
  /// In zh, this message translates to:
  /// **'已测 {done}/{total}'**
  String taskProgress(int done, int total);

  /// No description provided for @dueOn.
  ///
  /// In zh, this message translates to:
  /// **'截止 {date}'**
  String dueOn(String date);

  /// No description provided for @notDownloaded.
  ///
  /// In zh, this message translates to:
  /// **'未下载'**
  String get notDownloaded;

  /// No description provided for @downloadedAt.
  ///
  /// In zh, this message translates to:
  /// **'已下载 {time}'**
  String downloadedAt(String time);

  /// No description provided for @taskGone.
  ///
  /// In zh, this message translates to:
  /// **'任务已撤销'**
  String get taskGone;

  /// No description provided for @downloading.
  ///
  /// In zh, this message translates to:
  /// **'下载中'**
  String get downloading;

  /// No description provided for @downloadingBundle.
  ///
  /// In zh, this message translates to:
  /// **'正在下载任务包…'**
  String get downloadingBundle;

  /// No description provided for @downloadingPhotos.
  ///
  /// In zh, this message translates to:
  /// **'正在下载照片 {done}/{total}'**
  String downloadingPhotos(int done, int total);

  /// No description provided for @downloadFailed.
  ///
  /// In zh, this message translates to:
  /// **'下载失败'**
  String get downloadFailed;

  /// No description provided for @groupPhotos.
  ///
  /// In zh, this message translates to:
  /// **'群组照片'**
  String get groupPhotos;

  /// No description provided for @allDone.
  ///
  /// In zh, this message translates to:
  /// **'本任务所有点位已检测'**
  String get allDone;

  /// No description provided for @noPoints.
  ///
  /// In zh, this message translates to:
  /// **'没有符合条件的点位'**
  String get noPoints;

  /// No description provided for @filterAll.
  ///
  /// In zh, this message translates to:
  /// **'全部'**
  String get filterAll;

  /// No description provided for @filterTodo.
  ///
  /// In zh, this message translates to:
  /// **'待测'**
  String get filterTodo;

  /// No description provided for @filterLeak.
  ///
  /// In zh, this message translates to:
  /// **'泄漏'**
  String get filterLeak;

  /// No description provided for @filterInaccessible.
  ///
  /// In zh, this message translates to:
  /// **'不可达'**
  String get filterInaccessible;

  /// No description provided for @statusPendingUpload.
  ///
  /// In zh, this message translates to:
  /// **'待上传'**
  String get statusPendingUpload;

  /// No description provided for @statusRejected.
  ///
  /// In zh, this message translates to:
  /// **'被拒收'**
  String get statusRejected;

  /// No description provided for @leak.
  ///
  /// In zh, this message translates to:
  /// **'泄漏'**
  String get leak;

  /// No description provided for @statusMeasured.
  ///
  /// In zh, this message translates to:
  /// **'已测'**
  String get statusMeasured;

  /// No description provided for @statusTodo.
  ///
  /// In zh, this message translates to:
  /// **'待测'**
  String get statusTodo;

  /// No description provided for @component.
  ///
  /// In zh, this message translates to:
  /// **'{value, select, pump{泵} compressor{压缩机} agitator{搅拌器} valve{阀门} relief{泄压设备} sampling{取样连接系统} open_ended{开口阀或开口管线} flange{法兰} connector{连接件} other{其他}}'**
  String component(String value);

  /// No description provided for @medium.
  ///
  /// In zh, this message translates to:
  /// **'{value, select, gas{气体} light_liquid{轻液} heavy_liquid{重液} other{未知}}'**
  String medium(String value);

  /// No description provided for @inaccessible.
  ///
  /// In zh, this message translates to:
  /// **'不可达'**
  String get inaccessible;

  /// No description provided for @noPhoto.
  ///
  /// In zh, this message translates to:
  /// **'无照片'**
  String get noPhoto;

  /// No description provided for @takePhoto.
  ///
  /// In zh, this message translates to:
  /// **'拍照'**
  String get takePhoto;

  /// No description provided for @cameraError.
  ///
  /// In zh, this message translates to:
  /// **'相机不可用'**
  String get cameraError;

  /// No description provided for @retest.
  ///
  /// In zh, this message translates to:
  /// **'复测'**
  String get retest;

  /// No description provided for @pointNo.
  ///
  /// In zh, this message translates to:
  /// **'第 {n} 点'**
  String pointNo(int n);

  /// No description provided for @dwellRunning.
  ///
  /// In zh, this message translates to:
  /// **'正在检测，请先结束'**
  String get dwellRunning;

  /// No description provided for @back.
  ///
  /// In zh, this message translates to:
  /// **'返回'**
  String get back;

  /// No description provided for @nextPoint.
  ///
  /// In zh, this message translates to:
  /// **'下一点'**
  String get nextPoint;

  /// No description provided for @save.
  ///
  /// In zh, this message translates to:
  /// **'保存'**
  String get save;

  /// No description provided for @chooseVisual.
  ///
  /// In zh, this message translates to:
  /// **'请选择目视检查结果'**
  String get chooseVisual;

  /// No description provided for @needDwell.
  ///
  /// In zh, this message translates to:
  /// **'请先完成检测'**
  String get needDwell;

  /// No description provided for @chooseInstrument.
  ///
  /// In zh, this message translates to:
  /// **'请选择仪器'**
  String get chooseInstrument;

  /// No description provided for @needReading.
  ///
  /// In zh, this message translates to:
  /// **'请填写读数'**
  String get needReading;

  /// No description provided for @badNumber.
  ///
  /// In zh, this message translates to:
  /// **'数字格式不正确'**
  String get badNumber;

  /// No description provided for @badDilution.
  ///
  /// In zh, this message translates to:
  /// **'稀释倍数须不小于 1'**
  String get badDilution;

  /// No description provided for @visualDetection.
  ///
  /// In zh, this message translates to:
  /// **'目视检查'**
  String get visualDetection;

  /// No description provided for @visualHint.
  ///
  /// In zh, this message translates to:
  /// **'不可达点按 HJ 1230 做目视检查；有泄漏迹象时记为泄漏'**
  String get visualHint;

  /// No description provided for @visualNoLeak.
  ///
  /// In zh, this message translates to:
  /// **'无泄漏迹象'**
  String get visualNoLeak;

  /// No description provided for @visualLeak.
  ///
  /// In zh, this message translates to:
  /// **'有泄漏迹象'**
  String get visualLeak;

  /// No description provided for @instrumentDetection.
  ///
  /// In zh, this message translates to:
  /// **'仪器检测'**
  String get instrumentDetection;

  /// No description provided for @noInstruments.
  ///
  /// In zh, this message translates to:
  /// **'没有可用的仪器，请刷新'**
  String get noInstruments;

  /// No description provided for @noLiveInstrument.
  ///
  /// In zh, this message translates to:
  /// **'未连接仪器，可手工录入读数'**
  String get noLiveInstrument;

  /// No description provided for @dwellElapsed.
  ///
  /// In zh, this message translates to:
  /// **'已停留 {seconds} 秒'**
  String dwellElapsed(String seconds);

  /// No description provided for @dwellRemaining.
  ///
  /// In zh, this message translates to:
  /// **'至少还需 {seconds} 秒'**
  String dwellRemaining(int seconds);

  /// No description provided for @dwellMax.
  ///
  /// In zh, this message translates to:
  /// **'最大值 {value} μmol/mol'**
  String dwellMax(String value);

  /// No description provided for @flameoutWarning.
  ///
  /// In zh, this message translates to:
  /// **'检测中仪器熄火，本次读数无效，请重新点火后重测'**
  String get flameoutWarning;

  /// No description provided for @stopDwell.
  ///
  /// In zh, this message translates to:
  /// **'结束检测'**
  String get stopDwell;

  /// No description provided for @startDwell.
  ///
  /// In zh, this message translates to:
  /// **'开始检测（至少 {seconds} 秒）'**
  String startDwell(String seconds);

  /// No description provided for @dwellDone.
  ///
  /// In zh, this message translates to:
  /// **'{time} 起，停留 {seconds} 秒'**
  String dwellDone(String time, int seconds);

  /// No description provided for @dwellResult.
  ///
  /// In zh, this message translates to:
  /// **'最大值 {value} μmol/mol（{count} 个读数）'**
  String dwellResult(String value, int count);

  /// No description provided for @noDirectReading.
  ///
  /// In zh, this message translates to:
  /// **'没有有效读数'**
  String get noDirectReading;

  /// No description provided for @redoDwell.
  ///
  /// In zh, this message translates to:
  /// **'重测'**
  String get redoDwell;

  /// No description provided for @manualEntry.
  ///
  /// In zh, this message translates to:
  /// **'手工录入'**
  String get manualEntry;

  /// No description provided for @manualEntryHint.
  ///
  /// In zh, this message translates to:
  /// **'仪器无法连接时手工录入读数，记录标记为手工来源'**
  String get manualEntryHint;

  /// No description provided for @readingManual.
  ///
  /// In zh, this message translates to:
  /// **'读数'**
  String get readingManual;

  /// No description provided for @background.
  ///
  /// In zh, this message translates to:
  /// **'背景值'**
  String get background;

  /// No description provided for @dilution.
  ///
  /// In zh, this message translates to:
  /// **'稀释倍数'**
  String get dilution;

  /// No description provided for @evidence.
  ///
  /// In zh, this message translates to:
  /// **'现场照片'**
  String get evidence;

  /// No description provided for @retakePhoto.
  ///
  /// In zh, this message translates to:
  /// **'重拍'**
  String get retakePhoto;

  /// No description provided for @note.
  ///
  /// In zh, this message translates to:
  /// **'备注'**
  String get note;

  /// No description provided for @location.
  ///
  /// In zh, this message translates to:
  /// **'位置'**
  String get location;

  /// No description provided for @componentLabel.
  ///
  /// In zh, this message translates to:
  /// **'类型'**
  String get componentLabel;

  /// No description provided for @material.
  ///
  /// In zh, this message translates to:
  /// **'材质'**
  String get material;

  /// No description provided for @size.
  ///
  /// In zh, this message translates to:
  /// **'尺寸'**
  String get size;

  /// No description provided for @groupLabel.
  ///
  /// In zh, this message translates to:
  /// **'群组'**
  String get groupLabel;

  /// No description provided for @accessibility.
  ///
  /// In zh, this message translates to:
  /// **'可达性'**
  String get accessibility;

  /// No description provided for @thresholdLabel.
  ///
  /// In zh, this message translates to:
  /// **'泄漏阈值'**
  String get thresholdLabel;

  /// No description provided for @thresholdHint.
  ///
  /// In zh, this message translates to:
  /// **'净检测值 ≥ {value} μmol/mol 判为泄漏（{ref}）'**
  String thresholdHint(String value, String ref);

  /// No description provided for @lastDetection.
  ///
  /// In zh, this message translates to:
  /// **'上次检测'**
  String get lastDetection;

  /// No description provided for @noLeak.
  ///
  /// In zh, this message translates to:
  /// **'未泄漏'**
  String get noLeak;

  /// No description provided for @savedPending.
  ///
  /// In zh, this message translates to:
  /// **'已保存，等待上传'**
  String get savedPending;

  /// No description provided for @savedPendingHint.
  ///
  /// In zh, this message translates to:
  /// **'记录已保存在本机，联网后自动上传，服务器的判定结果会显示在这里'**
  String get savedPendingHint;

  /// No description provided for @verdictLeak.
  ///
  /// In zh, this message translates to:
  /// **'判定：泄漏'**
  String get verdictLeak;

  /// No description provided for @verdictNoLeak.
  ///
  /// In zh, this message translates to:
  /// **'判定：未泄漏'**
  String get verdictNoLeak;

  /// No description provided for @sv.
  ///
  /// In zh, this message translates to:
  /// **'净检测值'**
  String get sv;

  /// No description provided for @ruleRef.
  ///
  /// In zh, this message translates to:
  /// **'依据'**
  String get ruleRef;

  /// No description provided for @repairOpened.
  ///
  /// In zh, this message translates to:
  /// **'已生成维修单'**
  String get repairOpened;

  /// No description provided for @duplicateNote.
  ///
  /// In zh, this message translates to:
  /// **'该记录此前已上传（重复提交）'**
  String get duplicateNote;

  /// No description provided for @repairStatus.
  ///
  /// In zh, this message translates to:
  /// **'{status, select, open{待维修} attempted{已维修待复测} delayed{延迟修复} repaired{已修复} closed{已关闭} other{未知}}'**
  String repairStatus(String status);

  /// No description provided for @offlineCached.
  ///
  /// In zh, this message translates to:
  /// **'离线，显示的是缓存数据'**
  String get offlineCached;

  /// No description provided for @noRepairs.
  ///
  /// In zh, this message translates to:
  /// **'暂无待维修项'**
  String get noRepairs;

  /// No description provided for @foundAt.
  ///
  /// In zh, this message translates to:
  /// **'发现 {time}'**
  String foundAt(String time);

  /// No description provided for @repairDue.
  ///
  /// In zh, this message translates to:
  /// **'修复期限 {time}'**
  String repairDue(String time);

  /// No description provided for @overdue.
  ///
  /// In zh, this message translates to:
  /// **'已超期'**
  String get overdue;

  /// No description provided for @repairDetail.
  ///
  /// In zh, this message translates to:
  /// **'维修详情'**
  String get repairDetail;

  /// No description provided for @statusLabel.
  ///
  /// In zh, this message translates to:
  /// **'状态'**
  String get statusLabel;

  /// No description provided for @unit.
  ///
  /// In zh, this message translates to:
  /// **'装置'**
  String get unit;

  /// No description provided for @foundAtLabel.
  ///
  /// In zh, this message translates to:
  /// **'发现时间'**
  String get foundAtLabel;

  /// No description provided for @firstAttemptDue.
  ///
  /// In zh, this message translates to:
  /// **'首次维修期限'**
  String get firstAttemptDue;

  /// No description provided for @repairDueLabel.
  ///
  /// In zh, this message translates to:
  /// **'修复期限'**
  String get repairDueLabel;

  /// No description provided for @leakRecord.
  ///
  /// In zh, this message translates to:
  /// **'泄漏记录'**
  String get leakRecord;

  /// No description provided for @delay.
  ///
  /// In zh, this message translates to:
  /// **'延迟修复'**
  String get delay;

  /// No description provided for @addRepairAction.
  ///
  /// In zh, this message translates to:
  /// **'记录维修'**
  String get addRepairAction;

  /// No description provided for @repairActions.
  ///
  /// In zh, this message translates to:
  /// **'维修记录'**
  String get repairActions;

  /// No description provided for @none.
  ///
  /// In zh, this message translates to:
  /// **'无'**
  String get none;

  /// No description provided for @substantive.
  ///
  /// In zh, this message translates to:
  /// **'实质性维修'**
  String get substantive;

  /// No description provided for @retests.
  ///
  /// In zh, this message translates to:
  /// **'复测记录'**
  String get retests;

  /// No description provided for @methodTighten.
  ///
  /// In zh, this message translates to:
  /// **'紧固'**
  String get methodTighten;

  /// No description provided for @methodGasket.
  ///
  /// In zh, this message translates to:
  /// **'更换垫片'**
  String get methodGasket;

  /// No description provided for @methodPacking.
  ///
  /// In zh, this message translates to:
  /// **'更换填料'**
  String get methodPacking;

  /// No description provided for @methodSealant.
  ///
  /// In zh, this message translates to:
  /// **'注胶堵漏'**
  String get methodSealant;

  /// No description provided for @methodReplace.
  ///
  /// In zh, this message translates to:
  /// **'更换部件'**
  String get methodReplace;

  /// No description provided for @needMethod.
  ///
  /// In zh, this message translates to:
  /// **'请填写维修方法'**
  String get needMethod;

  /// No description provided for @repairTime.
  ///
  /// In zh, this message translates to:
  /// **'维修时间'**
  String get repairTime;

  /// No description provided for @change.
  ///
  /// In zh, this message translates to:
  /// **'修改'**
  String get change;

  /// No description provided for @repairMethod.
  ///
  /// In zh, this message translates to:
  /// **'维修方法'**
  String get repairMethod;

  /// No description provided for @substantiveHint.
  ///
  /// In zh, this message translates to:
  /// **'实质性维修后须复测（HJ 1230）'**
  String get substantiveHint;

  /// No description provided for @doneBy.
  ///
  /// In zh, this message translates to:
  /// **'维修人'**
  String get doneBy;

  /// No description provided for @zeroSpanCheck.
  ///
  /// In zh, this message translates to:
  /// **'零点与示值误差检查'**
  String get zeroSpanCheck;

  /// No description provided for @zeroSpanHint.
  ///
  /// In zh, this message translates to:
  /// **'检测前用零气和标准气核查仪器'**
  String get zeroSpanHint;

  /// No description provided for @backgroundRecord.
  ///
  /// In zh, this message translates to:
  /// **'背景值测定'**
  String get backgroundRecord;

  /// No description provided for @backgroundHint.
  ///
  /// In zh, this message translates to:
  /// **'不少于 5 个位置的环境背景值'**
  String get backgroundHint;

  /// No description provided for @recentQc.
  ///
  /// In zh, this message translates to:
  /// **'最近记录'**
  String get recentQc;

  /// No description provided for @passed.
  ///
  /// In zh, this message translates to:
  /// **'合格'**
  String get passed;

  /// No description provided for @failed.
  ///
  /// In zh, this message translates to:
  /// **'不合格'**
  String get failed;

  /// No description provided for @zero.
  ///
  /// In zh, this message translates to:
  /// **'零点'**
  String get zero;

  /// No description provided for @spanError.
  ///
  /// In zh, this message translates to:
  /// **'示值误差'**
  String get spanError;

  /// No description provided for @uploaded.
  ///
  /// In zh, this message translates to:
  /// **'已上传'**
  String get uploaded;

  /// No description provided for @backgroundValue.
  ///
  /// In zh, this message translates to:
  /// **'背景值'**
  String get backgroundValue;

  /// No description provided for @refresh.
  ///
  /// In zh, this message translates to:
  /// **'刷新'**
  String get refresh;

  /// No description provided for @noLiveReading.
  ///
  /// In zh, this message translates to:
  /// **'没有实时读数'**
  String get noLiveReading;

  /// No description provided for @badSpan.
  ///
  /// In zh, this message translates to:
  /// **'请填写零点读数、标准气浓度和读数'**
  String get badSpan;

  /// No description provided for @enterpriseOptional.
  ///
  /// In zh, this message translates to:
  /// **'企业（可选）'**
  String get enterpriseOptional;

  /// No description provided for @zeroReading.
  ///
  /// In zh, this message translates to:
  /// **'零气读数'**
  String get zeroReading;

  /// No description provided for @readLive.
  ///
  /// In zh, this message translates to:
  /// **'读取实时值'**
  String get readLive;

  /// No description provided for @spans.
  ///
  /// In zh, this message translates to:
  /// **'标准气'**
  String get spans;

  /// No description provided for @gasPpm.
  ///
  /// In zh, this message translates to:
  /// **'标准气浓度 μmol/mol'**
  String get gasPpm;

  /// No description provided for @reading.
  ///
  /// In zh, this message translates to:
  /// **'读数'**
  String get reading;

  /// No description provided for @zeroSpanLimits.
  ///
  /// In zh, this message translates to:
  /// **'由服务器判定：零点不超过 ±10 μmol/mol，示值误差不大于 ±10%（HJ 1230 6.1.4）'**
  String get zeroSpanLimits;

  /// No description provided for @chooseUnit.
  ///
  /// In zh, this message translates to:
  /// **'请选择装置'**
  String get chooseUnit;

  /// No description provided for @needFiveValues.
  ///
  /// In zh, this message translates to:
  /// **'至少需要 5 个背景值'**
  String get needFiveValues;

  /// No description provided for @noUnits.
  ///
  /// In zh, this message translates to:
  /// **'下载检测任务后可选择其装置'**
  String get noUnits;

  /// No description provided for @backgroundValues.
  ///
  /// In zh, this message translates to:
  /// **'背景值读数'**
  String get backgroundValues;

  /// No description provided for @capture.
  ///
  /// In zh, this message translates to:
  /// **'采集'**
  String get capture;

  /// No description provided for @pointN.
  ///
  /// In zh, this message translates to:
  /// **'位置 {n}'**
  String pointN(int n);

  /// No description provided for @addValue.
  ///
  /// In zh, this message translates to:
  /// **'增加读数'**
  String get addValue;

  /// No description provided for @meanValue.
  ///
  /// In zh, this message translates to:
  /// **'平均值 {value} μmol/mol'**
  String meanValue(String value);

  /// No description provided for @allUploaded.
  ///
  /// In zh, this message translates to:
  /// **'全部已上传'**
  String get allUploaded;

  /// No description provided for @pendingCount.
  ///
  /// In zh, this message translates to:
  /// **'{count} 条待上传'**
  String pendingCount(int count);

  /// No description provided for @uploadHint.
  ///
  /// In zh, this message translates to:
  /// **'联网后自动上传'**
  String get uploadHint;

  /// No description provided for @lastUpload.
  ///
  /// In zh, this message translates to:
  /// **'上次上传 {time}'**
  String lastUpload(String time);

  /// No description provided for @uploadNow.
  ///
  /// In zh, this message translates to:
  /// **'立即上传'**
  String get uploadNow;

  /// No description provided for @rejectedTitle.
  ///
  /// In zh, this message translates to:
  /// **'待处理（{count}）'**
  String rejectedTitle(int count);

  /// No description provided for @rejectedHint.
  ///
  /// In zh, this message translates to:
  /// **'服务器拒收了以下记录，不会自动重试。请核对原因，必要时重新检测或联系管理员。'**
  String get rejectedHint;

  /// No description provided for @waitingTitle.
  ///
  /// In zh, this message translates to:
  /// **'等待上传'**
  String get waitingTitle;

  /// No description provided for @kindFile.
  ///
  /// In zh, this message translates to:
  /// **'照片'**
  String get kindFile;

  /// No description provided for @kindDetection.
  ///
  /// In zh, this message translates to:
  /// **'检测记录'**
  String get kindDetection;

  /// No description provided for @kindRepairAction.
  ///
  /// In zh, this message translates to:
  /// **'维修记录'**
  String get kindRepairAction;

  /// No description provided for @kindGroupPhoto.
  ///
  /// In zh, this message translates to:
  /// **'群组照片'**
  String get kindGroupPhoto;

  /// No description provided for @kindMarking.
  ///
  /// In zh, this message translates to:
  /// **'点位标注'**
  String get kindMarking;

  /// No description provided for @attempts.
  ///
  /// In zh, this message translates to:
  /// **'已尝试 {count} 次'**
  String attempts(int count);

  /// No description provided for @dismiss.
  ///
  /// In zh, this message translates to:
  /// **'知道了'**
  String get dismiss;

  /// No description provided for @dismissConfirm.
  ///
  /// In zh, this message translates to:
  /// **'从待处理列表中移除这条记录？本机已保存的数据不受影响。'**
  String get dismissConfirm;

  /// No description provided for @noGroups.
  ///
  /// In zh, this message translates to:
  /// **'本任务没有群组'**
  String get noGroups;

  /// No description provided for @pointCount.
  ///
  /// In zh, this message translates to:
  /// **'{count} 个点'**
  String pointCount(int count);

  /// No description provided for @photoVersion.
  ///
  /// In zh, this message translates to:
  /// **'照片 v{version}'**
  String photoVersion(int version);

  /// No description provided for @retry.
  ///
  /// In zh, this message translates to:
  /// **'重试'**
  String get retry;

  /// No description provided for @photoVersions.
  ///
  /// In zh, this message translates to:
  /// **'照片版本'**
  String get photoVersions;

  /// No description provided for @confirmMarking.
  ///
  /// In zh, this message translates to:
  /// **'标注确认'**
  String get confirmMarking;

  /// No description provided for @markingHint.
  ///
  /// In zh, this message translates to:
  /// **'在当前总览照片上核对点位位置：选中点位后点击照片放置。新增点位请在网页端标注。'**
  String get markingHint;

  /// No description provided for @newGroupPhoto.
  ///
  /// In zh, this message translates to:
  /// **'新照片'**
  String get newGroupPhoto;

  /// No description provided for @photoQueued.
  ///
  /// In zh, this message translates to:
  /// **'照片已保存，等待上传'**
  String get photoQueued;

  /// No description provided for @photoDetail.
  ///
  /// In zh, this message translates to:
  /// **'局部'**
  String get photoDetail;

  /// No description provided for @photoOverview.
  ///
  /// In zh, this message translates to:
  /// **'总览'**
  String get photoOverview;

  /// No description provided for @photoActive.
  ///
  /// In zh, this message translates to:
  /// **'当前'**
  String get photoActive;

  /// No description provided for @photoRetired.
  ///
  /// In zh, this message translates to:
  /// **'历史'**
  String get photoRetired;

  /// No description provided for @overviewHint.
  ///
  /// In zh, this message translates to:
  /// **'总览照片会替换当前照片，上传后请重新确认点位位置'**
  String get overviewHint;

  /// No description provided for @detailHint.
  ///
  /// In zh, this message translates to:
  /// **'局部照片作为补充，不替换总览照片'**
  String get detailHint;

  /// No description provided for @scopeNote.
  ///
  /// In zh, this message translates to:
  /// **'拍摄范围说明'**
  String get scopeNote;

  /// No description provided for @selectPointFirst.
  ///
  /// In zh, this message translates to:
  /// **'请先选择一个点位'**
  String get selectPointFirst;

  /// No description provided for @discardChanges.
  ///
  /// In zh, this message translates to:
  /// **'放弃修改？'**
  String get discardChanges;

  /// No description provided for @discardChangesHint.
  ///
  /// In zh, this message translates to:
  /// **'已移动的点位尚未保存'**
  String get discardChangesHint;

  /// No description provided for @saveCount.
  ///
  /// In zh, this message translates to:
  /// **'保存（{count}）'**
  String saveCount(int count);

  /// No description provided for @tapToPlace.
  ///
  /// In zh, this message translates to:
  /// **'点击照片放置 {code}'**
  String tapToPlace(String code);
}

class _L10nDelegate extends LocalizationsDelegate<L10n> {
  const _L10nDelegate();

  @override
  Future<L10n> load(Locale locale) {
    return SynchronousFuture<L10n>(lookupL10n(locale));
  }

  @override
  bool isSupported(Locale locale) =>
      <String>['en', 'zh'].contains(locale.languageCode);

  @override
  bool shouldReload(_L10nDelegate old) => false;
}

L10n lookupL10n(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'en':
      return L10nEn();
    case 'zh':
      return L10nZh();
  }

  throw FlutterError(
    'L10n.delegate failed to load unsupported locale "$locale". This is likely '
    'an issue with the localizations generation tool. Please file an issue '
    'on GitHub with a reproducible sample app and the gen-l10n configuration '
    'that was used.',
  );
}
