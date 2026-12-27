import 'package:material_ui/material_ui.dart';

import 'syncy_colors.dart';
import 'syncy_text.dart';

class AppTheme {
  const AppTheme._();

  static ThemeData get dark {
    const scheme = ColorScheme.dark(
      primary: SyncyColors.accent,
      onPrimary: Colors.white,
      secondary: SyncyColors.accentAlt,
      onSecondary: Colors.white,
      surface: SyncyColors.surface,
      onSurface: SyncyColors.text,
      error: SyncyColors.danger,
      onError: Colors.white,
    );

    return ThemeData(
      useMaterial3: true,
      brightness: Brightness.dark,
      colorScheme: scheme,
      scaffoldBackgroundColor: SyncyColors.background,
      splashColor: SyncyColors.accentSoft,
      highlightColor: Colors.transparent,
      dividerTheme: const DividerThemeData(
        color: SyncyColors.border,
        thickness: 1,
        space: 1,
      ),
      textTheme: const TextTheme(
        titleLarge: SyncyText.dialogTitle,
        titleMedium: SyncyText.cardTitle,
        bodyMedium: SyncyText.body,
        bodySmall: SyncyText.muted,
        labelLarge: TextStyle(
          color: SyncyColors.text,
          fontSize: 14,
          fontWeight: FontWeight.w600,
        ),
      ),
      navigationBarTheme: NavigationBarThemeData(
        height: 70,
        backgroundColor: SyncyColors.surface,
        surfaceTintColor: Colors.transparent,
        indicatorColor: SyncyColors.accentSoft,
        indicatorShape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(14),
        ),
        labelBehavior: NavigationDestinationLabelBehavior.alwaysShow,
        iconTheme: WidgetStateProperty.resolveWith((states) {
          final selected = states.contains(WidgetState.selected);
          return IconThemeData(
            size: 24,
            color: selected ? SyncyColors.accent : SyncyColors.muted,
          );
        }),
        labelTextStyle: WidgetStateProperty.resolveWith((states) {
          final selected = states.contains(WidgetState.selected);
          return TextStyle(
            fontSize: 12,
            fontWeight: FontWeight.w600,
            color: selected ? SyncyColors.text : SyncyColors.muted,
          );
        }),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: SyncyColors.surfaceRaised,
        hintStyle: const TextStyle(color: SyncyColors.muted),
        labelStyle: const TextStyle(color: SyncyColors.muted),
        contentPadding: const EdgeInsets.symmetric(
          horizontal: 16,
          vertical: 16,
        ),
        border: _border(SyncyColors.border),
        enabledBorder: _border(SyncyColors.border),
        focusedBorder: _border(SyncyColors.accent, 1.5),
        errorBorder: _border(SyncyColors.danger),
        focusedErrorBorder: _border(SyncyColors.danger, 1.5),
      ),
      snackBarTheme: SnackBarThemeData(
        backgroundColor: SyncyColors.surfaceRaised,
        contentTextStyle: const TextStyle(color: SyncyColors.text),
        behavior: SnackBarBehavior.floating,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
      ),
    );
  }
}

OutlineInputBorder _border(Color color, [double width = 1]) {
  return OutlineInputBorder(
    borderRadius: BorderRadius.circular(14),
    borderSide: BorderSide(color: color, width: width),
  );
}
