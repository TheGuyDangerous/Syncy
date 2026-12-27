import 'package:material_ui/material_ui.dart';

import '../../controllers/sync_controller.dart';
import 'home_shell_state.dart';

class HomeShell extends StatefulWidget {
  final SyncController sync;

  const HomeShell({super.key, required this.sync});

  @override
  State<HomeShell> createState() => HomeShellState();
}
