import 'package:flutter/material.dart';

import '../app/services.dart';
import 'brand_mark.dart';
import 'common.dart';

class LoginPage extends StatefulWidget {
  const LoginPage({super.key});

  @override
  State<LoginPage> createState() => _LoginPageState();
}

class _LoginPageState extends State<LoginPage> {
  final _server = TextEditingController();
  final _user = TextEditingController();
  final _pass = TextEditingController();
  bool _busy = false;
  bool _obscure = true;
  String? _error;
  bool _init = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_init) return;
    _init = true;
    final s = Services.of(context).session;
    _server.text = s.serverUrl;
    _user.text = s.user?.username ?? '';
  }

  @override
  void dispose() {
    _server.dispose();
    _user.dispose();
    _pass.dispose();
    super.dispose();
  }

  Future<void> _login() async {
    final t = tr(context);
    if (_server.text.trim().isEmpty) {
      setState(() => _error = t.serverRequired);
      return;
    }
    if (_user.text.trim().isEmpty || _pass.text.isEmpty) {
      setState(() => _error = t.credentialsRequired);
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await Services.of(context).session.login(_server.text, _user.text, _pass.text);
    } catch (e) {
      if (mounted) setState(() => _error = errorText(context, e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = tr(context);
    final session = Services.of(context).session;
    final theme = Theme.of(context);
    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 420),
              child: AutofillGroup(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    const Center(child: BrandMark(size: 64)),
                    const SizedBox(height: 8),
                    Text(t.appName, textAlign: TextAlign.center, style: theme.textTheme.headlineSmall),
                    const SizedBox(height: 4),
                    Text(t.loginSubtitle, textAlign: TextAlign.center, style: theme.textTheme.bodyMedium?.copyWith(color: theme.colorScheme.outline)),
                    const SizedBox(height: 24),
                    if (session.expired)
                      Card(
                        color: theme.colorScheme.errorContainer,
                        child: Padding(padding: const EdgeInsets.all(12), child: Text(t.sessionExpired)),
                      ),
                    const SizedBox(height: 8),
                    TextField(
                      controller: _server,
                      keyboardType: TextInputType.url,
                      decoration: InputDecoration(labelText: t.serverUrl, hintText: 'http://192.168.1.10:18650', prefixIcon: const Icon(Icons.dns_outlined)),
                    ),
                    const SizedBox(height: 12),
                    TextField(
                      controller: _user,
                      autofillHints: const [AutofillHints.username],
                      decoration: InputDecoration(labelText: t.username, prefixIcon: const Icon(Icons.person_outline)),
                    ),
                    const SizedBox(height: 12),
                    TextField(
                      controller: _pass,
                      obscureText: _obscure,
                      autofillHints: const [AutofillHints.password],
                      onSubmitted: (_) => _login(),
                      decoration: InputDecoration(
                        labelText: t.password,
                        prefixIcon: const Icon(Icons.lock_outline),
                        suffixIcon: IconButton(
                          icon: Icon(_obscure ? Icons.visibility_outlined : Icons.visibility_off_outlined),
                          onPressed: () => setState(() => _obscure = !_obscure),
                        ),
                      ),
                    ),
                    if (_error != null) ...[
                      const SizedBox(height: 12),
                      Text(_error!, style: TextStyle(color: theme.colorScheme.error)),
                    ],
                    const SizedBox(height: 20),
                    FilledButton(
                      onPressed: _busy ? null : _login,
                      child: _busy
                          ? const SizedBox(width: 20, height: 20, child: CircularProgressIndicator(strokeWidth: 2))
                          : Text(t.login),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
