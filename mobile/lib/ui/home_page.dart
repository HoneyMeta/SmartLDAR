import 'dart:async';

import 'package:flutter/material.dart';

import '../app/services.dart';
import '../app/session.dart';
import '../instruments/driver.dart';
import 'common.dart';
import 'instrument_page.dart';
import 'qc/qc_tab.dart';
import 'queue_tab.dart';
import 'repairs/repairs_tab.dart';
import 'settings_page.dart';
import 'tasks/tasks_tab.dart';

enum _Tab { tasks, repairs, qc, uploads }

class HomePage extends StatefulWidget {
  const HomePage({super.key});

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  _Tab _tab = _Tab.tasks;
  bool _started = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_started) return;
    _started = true;
    final s = Services.of(context);
    unawaited(s.session.refreshMe().catchError((Object _) {}));
  }

  List<_Tab> _tabs(Session s) => [
        _Tab.tasks,
        if (s.user?.can(Perm.detectRead) ?? false) _Tab.repairs,
        if (s.user?.can(Perm.qcWrite) ?? false) _Tab.qc,
        _Tab.uploads,
      ];

  @override
  Widget build(BuildContext context) {
    final s = Services.of(context);
    final t = tr(context);
    return ListenableBuilder(
      listenable: s.session,
      builder: (context, _) {
        final user = s.session.user;
        if (user == null) return const SizedBox.shrink();
        final tabs = _tabs(s.session);
        if (!tabs.contains(_tab)) _tab = _Tab.tasks;
        final title = switch (_tab) {
          _Tab.tasks => t.tabTasks,
          _Tab.repairs => t.tabRepairs,
          _Tab.qc => t.tabQc,
          _Tab.uploads => t.tabUploads,
        };
        return Scaffold(
          appBar: AppBar(
            title: Text(title),
            actions: [
              const _InstrumentButton(),
              IconButton(
                tooltip: t.settings,
                icon: const Icon(Icons.settings_outlined),
                onPressed: () => Navigator.push(context, MaterialPageRoute<void>(builder: (_) => const SettingsPage())),
              ),
            ],
          ),
          body: Column(
            children: [
              if (user.mustChangePassword)
                MaterialBanner(content: Text(t.mustChangePassword), actions: const [SizedBox.shrink()]),
              Expanded(
                child: switch (_tab) {
                  _Tab.tasks => const TasksTab(),
                  _Tab.repairs => const RepairsTab(),
                  _Tab.qc => const QcTab(),
                  _Tab.uploads => const QueueTab(),
                },
              ),
            ],
          ),
          bottomNavigationBar: StreamBuilder<int>(
            stream: s.db.watchPendingCount(user.id),
            builder: (context, snap) {
              final pending = snap.data ?? 0;
              return NavigationBar(
                selectedIndex: tabs.indexOf(_tab),
                onDestinationSelected: (i) => setState(() => _tab = tabs[i]),
                destinations: [
                  for (final tab in tabs)
                    switch (tab) {
                      _Tab.tasks => NavigationDestination(icon: const Icon(Icons.checklist), label: t.tabTasks),
                      _Tab.repairs => NavigationDestination(icon: const Icon(Icons.build_outlined), label: t.tabRepairs),
                      _Tab.qc => NavigationDestination(icon: const Icon(Icons.science_outlined), label: t.tabQc),
                      _Tab.uploads => NavigationDestination(
                          icon: Badge(isLabelVisible: pending > 0, label: Text('$pending'), child: const Icon(Icons.cloud_upload_outlined)),
                          label: t.tabUploads,
                        ),
                    },
                ],
              );
            },
          ),
        );
      },
    );
  }
}

/// App bar shortcut to the instrument page, coloured by the link state.
class _InstrumentButton extends StatelessWidget {
  const _InstrumentButton();

  @override
  Widget build(BuildContext context) {
    final hub = Services.of(context).hub;
    final t = tr(context);
    return ListenableBuilder(
      listenable: hub,
      builder: (context, _) {
        final color = switch (hub.state) {
          DriverState.connected => okColor,
          DriverState.connecting => pendingColor,
          DriverState.disconnected => Theme.of(context).colorScheme.outline,
        };
        return IconButton(
          tooltip: t.instrument,
          icon: Icon(Icons.sensors, color: color),
          onPressed: () => Navigator.push(context, MaterialPageRoute<void>(builder: (_) => const InstrumentPage())),
        );
      },
    );
  }
}
