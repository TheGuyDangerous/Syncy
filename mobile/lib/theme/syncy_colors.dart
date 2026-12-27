import 'package:material_ui/material_ui.dart';

class SyncyColors {
  const SyncyColors._();

  static const Color background = Color(0xFF0B0D12);
  static const Color surface = Color(0xFF12151C);
  static const Color surfaceRaised = Color(0xFF171B24);
  static const Color border = Color(0xFF222735);
  static const Color text = Color(0xFFE7E9EE);
  static const Color muted = Color(0xFF8B93A7);
  static const Color accent = Color(0xFF5B8CFF);
  static const Color accentAlt = Color(0xFF7C5CFF);

  static const Color danger = Color(0xFFF2555A);

  static const Color accentSoft = Color.fromARGB(38, 91, 140, 255);
  static const Color accentGlow = Color.fromARGB(77, 91, 140, 255);
  static const Color brandGlow = Color.fromARGB(82, 124, 92, 255);
  static const Color dangerSoft = Color.fromARGB(38, 242, 85, 90);

  static const LinearGradient brandGradient = LinearGradient(
    begin: Alignment.topLeft,
    end: Alignment.bottomRight,
    colors: [accent, accentAlt],
  );
}
