import 'package:material_ui/material_ui.dart';

import 'screens/start/start_screen.dart';
import 'services/engine_client.dart';
import 'services/engine_library.dart';
import 'theme/app_theme.dart';

class SyncyApp extends StatelessWidget {
  final Future<EngineClient> Function() startEngine;

  const SyncyApp({super.key, this.startEngine = startEngineOnPhone});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Syncy',
      debugShowCheckedModeBanner: false,
      theme: AppTheme.dark,
      home: StartScreen(startEngine: startEngine),
    );
  }
}
