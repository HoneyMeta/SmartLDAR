import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';

import '../l10n/gen/app_localizations.dart';
import '../ui/home_page.dart';
import '../ui/login_page.dart';
import 'services.dart';

const brandColor = Color(0xFF006E78);

ThemeData buildTheme() {
  final scheme = ColorScheme.fromSeed(seedColor: brandColor).copyWith(primary: brandColor, onPrimary: Colors.white);
  return ThemeData(
    useMaterial3: true,
    colorScheme: scheme,
    appBarTheme: AppBarTheme(backgroundColor: scheme.surface, foregroundColor: scheme.onSurface),
    inputDecorationTheme: const InputDecorationTheme(border: OutlineInputBorder(), isDense: true),
  );
}

class SmartLdarApp extends StatefulWidget {
  const SmartLdarApp({super.key, required this.services});

  final AppServices services;

  @override
  State<SmartLdarApp> createState() => _SmartLdarAppState();
}

class _SmartLdarAppState extends State<SmartLdarApp> {
  final _nav = GlobalKey<NavigatorState>();
  late bool _loggedIn = widget.services.session.loggedIn;

  @override
  void initState() {
    super.initState();
    widget.services.session.addListener(_onSession);
  }

  @override
  void dispose() {
    widget.services.session.removeListener(_onSession);
    super.dispose();
  }

  void _onSession() {
    final now = widget.services.session.loggedIn;
    if (now == _loggedIn) return;
    // Login state changed (logout or the token expired): drop every pushed page.
    _nav.currentState?.popUntil((r) => r.isFirst);
    setState(() => _loggedIn = now);
  }

  @override
  Widget build(BuildContext context) {
    return Services(
      services: widget.services,
      child: MaterialApp(
        navigatorKey: _nav,
        onGenerateTitle: (c) => L10n.of(c).appName,
        theme: buildTheme(),
        localizationsDelegates: const [
          L10n.delegate,
          GlobalMaterialLocalizations.delegate,
          GlobalWidgetsLocalizations.delegate,
          GlobalCupertinoLocalizations.delegate,
        ],
        supportedLocales: L10n.supportedLocales,
        localeResolutionCallback: (locale, supported) =>
            locale?.languageCode == 'en' ? const Locale('en') : const Locale('zh'),
        home: _loggedIn ? const HomePage(key: ValueKey('home')) : const LoginPage(key: ValueKey('login')),
      ),
    );
  }
}
