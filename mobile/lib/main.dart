// 蜂元智能LDAR 移动端. Copyright HoneyMeta. Licensed under AGPL-3.0-or-later.

import 'package:flutter/material.dart';

import 'app/app.dart';
import 'app/services.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final services = await AppServices.create();
  runApp(SmartLdarApp(services: services));
}
