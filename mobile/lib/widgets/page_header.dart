import 'package:material_ui/material_ui.dart';

import '../theme/syncy_text.dart';

class PageHeader extends StatelessWidget {
  final String title;
  final String subtitle;

  const PageHeader({super.key, required this.title, required this.subtitle});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 18, 20, 14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(title, style: SyncyText.screenTitle),
          const SizedBox(height: 3),
          Text(subtitle, style: SyncyText.muted),
        ],
      ),
    );
  }
}
