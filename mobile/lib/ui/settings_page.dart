import 'package:flutter/material.dart';

import '../app/services.dart';
import 'common.dart';

class SettingsPage extends StatefulWidget {
  const SettingsPage({super.key});

  @override
  State<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
  bool _registering = false;

  Future<void> _register() async {
    final s = Services.of(context);
    setState(() => _registering = true);
    try {
      final ok = await s.session.registerDevice();
      if (mounted) showSnack(context, ok ? tr(context).deviceRegistered : tr(context).deviceRegisterUnsupported);
    } catch (e) {
      if (mounted) showSnack(context, errorText(context, e));
    } finally {
      if (mounted) setState(() => _registering = false);
    }
  }

  Future<void> _logout() async {
    final s = Services.of(context);
    final t = tr(context);
    final uid = s.session.user?.id;
    final pending = uid == null ? 0 : await s.db.watchPendingCount(uid).first;
    if (!mounted) return;
    final ok = await confirmDialog(context, t.logout, pending > 0 ? t.logoutPending(pending) : t.logoutConfirm, ok: t.logout);
    if (!ok) return;
    await s.hub.release();
    await s.session.logout();
  }

  @override
  Widget build(BuildContext context) {
    final s = Services.of(context);
    final t = tr(context);
    return Scaffold(
      appBar: AppBar(title: Text(t.settings)),
      body: ListenableBuilder(
        listenable: s.session,
        builder: (context, _) {
          final user = s.session.user;
          final dev = s.session.device;
          return ListView(
            children: [
              SectionTitle(t.account),
              ListTile(
                leading: const Icon(Icons.person_outline),
                title: Text(user?.name ?? ''),
                subtitle: Text(user?.username ?? ''),
              ),
              ListTile(leading: const Icon(Icons.dns_outlined), title: Text(t.serverUrl), subtitle: Text(s.session.serverUrl)),
              SectionTitle(t.deviceSection),
              ListTile(
                leading: const Icon(Icons.key_outlined),
                title: Text(t.deviceId),
                subtitle: SelectableText(dev?.deviceId ?? '—'),
              ),
              FutureBuilder<bool>(
                future: s.session.isDeviceRegistered(),
                builder: (context, snap) => ListTile(
                  leading: Icon(snap.data == true ? Icons.verified_outlined : Icons.gpp_maybe_outlined,
                      color: snap.data == true ? okColor : Theme.of(context).colorScheme.error),
                  title: Text(snap.data == true ? t.deviceRegistered : t.deviceNotRegistered),
                  subtitle: Text(t.deviceSignHint),
                  trailing: snap.data == true
                      ? null
                      : TextButton(onPressed: _registering ? null : _register, child: Text(t.register)),
                ),
              ),
              FutureBuilder<int>(
                future: user == null ? Future.value(0) : s.db.pendingOfOthers(user.id),
                builder: (context, snap) => (snap.data ?? 0) == 0
                    ? const SizedBox.shrink()
                    : ListTile(leading: const Icon(Icons.people_outline), title: Text(t.othersPending(snap.data!))),
              ),
              SectionTitle(t.about),
              ListTile(
                leading: const Icon(Icons.info_outline),
                title: Text(t.appName),
                subtitle: Text(t.licenseNote),
              ),
              Padding(
                padding: const EdgeInsets.all(16),
                child: OutlinedButton.icon(
                  icon: const Icon(Icons.logout),
                  label: Text(t.logout),
                  onPressed: _logout,
                ),
              ),
            ],
          );
        },
      ),
    );
  }
}
