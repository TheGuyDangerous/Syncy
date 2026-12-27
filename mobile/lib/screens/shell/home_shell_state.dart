import 'package:material_ui/material_ui.dart';

import '../../widgets/bottom_bar.dart';
import '../devices/devices_screen.dart';
import '../folders/folders_screen.dart';
import '../settings/settings_screen.dart';
import 'home_shell.dart';

class HomeShellState extends State<HomeShell> {
  late final AppLifecycleListener _lifecycle;
  int _index = 0;

  @override
  void initState() {
    super.initState();
    _lifecycle = AppLifecycleListener(
      onShow: widget.sync.watch,
      onHide: widget.sync.rest,
    );
    widget.sync.watch();
  }

  @override
  void dispose() {
    _lifecycle.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: SafeArea(
        bottom: false,
        child: ListenableBuilder(
          listenable: widget.sync,
          builder: (context, _) => IndexedStack(
            index: _index,
            children: [
              FoldersScreen(sync: widget.sync),
              DevicesScreen(sync: widget.sync),
              SettingsScreen(sync: widget.sync),
            ],
          ),
        ),
      ),
      bottomNavigationBar: BottomBar(
        index: _index,
        onSelected: (index) => setState(() => _index = index),
      ),
    );
  }
}
