import 'package:material_ui/material_ui.dart';

import '../theme/syncy_colors.dart';
import '../theme/syncy_text.dart';

class Notice extends StatelessWidget {
  final String text;

  const Notice(this.text, {super.key});

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: SyncyColors.dangerSoft,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: SyncyColors.danger),
      ),
      child: Text(text, style: SyncyText.body),
    );
  }
}
