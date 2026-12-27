import 'package:material_ui/material_ui.dart';

import '../../services/engine_client.dart';
import 'start_screen_state.dart';

class StartScreen extends StatefulWidget {
  final Future<EngineClient> Function() startEngine;

  const StartScreen({super.key, required this.startEngine});

  @override
  State<StartScreen> createState() => StartScreenState();
}
