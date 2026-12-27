import 'package:material_ui/material_ui.dart';

import 'syncy_colors.dart';

class SyncyText {
  const SyncyText._();

  static const List<String> _monoStack = ['Roboto Mono', 'monospace'];

  static const TextStyle screenTitle = TextStyle(
    color: SyncyColors.text,
    fontSize: 24,
    fontWeight: FontWeight.w700,
    letterSpacing: -0.5,
    height: 1.1,
  );
  static const TextStyle dialogTitle = TextStyle(
    color: SyncyColors.text,
    fontSize: 18,
    fontWeight: FontWeight.w700,
  );
  static const TextStyle cardTitle = TextStyle(
    color: SyncyColors.text,
    fontSize: 15,
    fontWeight: FontWeight.w600,
  );
  static const TextStyle eyebrow = TextStyle(
    color: SyncyColors.muted,
    fontSize: 12,
    fontWeight: FontWeight.w700,
    letterSpacing: 1,
  );
  static const TextStyle body = TextStyle(
    color: SyncyColors.text,
    fontSize: 14,
    height: 1.45,
  );
  static const TextStyle muted = TextStyle(
    color: SyncyColors.muted,
    fontSize: 13,
    height: 1.45,
  );
  static const TextStyle stat = TextStyle(
    color: SyncyColors.text,
    fontSize: 22,
    fontWeight: FontWeight.w700,
    letterSpacing: -0.5,
  );
  static const TextStyle mono = TextStyle(
    fontFamily: 'monospace',
    fontFamilyFallback: _monoStack,
    color: SyncyColors.muted,
    fontSize: 13,
    letterSpacing: 0.2,
    height: 1.35,
  );
  static const TextStyle monoStrong = TextStyle(
    fontFamily: 'monospace',
    fontFamilyFallback: _monoStack,
    color: SyncyColors.text,
    fontSize: 13,
    letterSpacing: 0.2,
    height: 1.35,
  );
}
