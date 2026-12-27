import 'package:material_ui/material_ui.dart';

import '../theme/syncy_colors.dart';
import 'brand_button_label.dart';

class BrandButton extends StatelessWidget {
  final String label;
  final VoidCallback? onPressed;
  final bool loading;
  final IconData? icon;

  const BrandButton({
    super.key,
    required this.label,
    required this.onPressed,
    this.loading = false,
    this.icon,
  });

  @override
  Widget build(BuildContext context) {
    final isEnabled = onPressed != null && !loading;

    return Opacity(
      opacity: isEnabled ? 1 : 0.55,
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          onTap: isEnabled ? onPressed : null,
          borderRadius: BorderRadius.circular(14),
          child: Ink(
            height: 54,
            decoration: BoxDecoration(
              gradient: SyncyColors.brandGradient,
              borderRadius: BorderRadius.circular(14),
            ),
            child: Center(
              child: BrandButtonLabel(
                label: label,
                loading: loading,
                icon: icon,
              ),
            ),
          ),
        ),
      ),
    );
  }
}
