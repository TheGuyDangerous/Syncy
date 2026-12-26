import 'package:material_ui/material_ui.dart';

import '../theme/syncy_colors.dart';
import '../theme/syncy_text.dart';

class SectionCard extends StatelessWidget {
  final String title;
  final Widget child;

  const SectionCard({super.key, required this.title, required this.child});

  @override
  Widget build(BuildContext context) {
    return Material(
      color: SyncyColors.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(18),
        side: const BorderSide(color: SyncyColors.border),
      ),
      child: Container(
        width: double.infinity,
        padding: const EdgeInsets.all(18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(title.toUpperCase(), style: SyncyText.eyebrow),
            const SizedBox(height: 16),
            child,
          ],
        ),
      ),
    );
  }
}
