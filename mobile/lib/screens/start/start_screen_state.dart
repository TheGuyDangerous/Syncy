import 'package:material_ui/material_ui.dart';

import '../../controllers/sync_controller.dart';
import '../../services/phone.dart';
import '../../widgets/start/file_access_needed.dart';
import '../../widgets/start/start_failed.dart';
import '../../widgets/start/starting.dart';
import '../shell/home_shell.dart';
import 'start_screen.dart';

class StartScreenState extends State<StartScreen> {
  late final AppLifecycleListener _lifecycle;
  SyncController? _sync;
  String? _error;
  bool _needsAccess = false;
  bool _isStarting = false;

  @override
  void initState() {
    super.initState();
    _lifecycle = AppLifecycleListener(onResume: _start);
    _start();
  }

  @override
  void dispose() {
    _lifecycle.dispose();
    _sync?.dispose();
    super.dispose();
  }

  Future<void> _start() async {
    if (_sync != null || _isStarting) return;
    _isStarting = true;
    try {
      _needsAccess = !await Phone.hasFileAccess();
      if (!_needsAccess) _sync = SyncController(await widget.startEngine());
      _error = null;
    } catch (e) {
      _error = '$e';
    }
    _isStarting = false;
    if (mounted) setState(() {});
  }

  @override
  Widget build(BuildContext context) {
    final sync = _sync;
    if (sync != null) return HomeShell(sync: sync);
    if (_needsAccess) return const FileAccessNeeded();
    if (_error != null) return StartFailed(reason: _error!, onRetry: _start);
    return const Starting();
  }
}
