import 'package:material_ui/material_ui.dart';

import '../theme/syncy_text.dart';

class ItemRow extends StatelessWidget {
  final String title;
  final String detail;
  final Widget? leading;
  final Widget? trailing;
  final VoidCallback? onTap;

  const ItemRow({
    super.key,
    required this.title,
    this.detail = '',
    this.leading,
    this.trailing,
    this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return ListTile(
      contentPadding: EdgeInsets.zero,
      minLeadingWidth: 8,
      leading: leading,
      title: Text(title, style: SyncyText.cardTitle),
      subtitle: detail.isEmpty ? null : Text(detail, style: SyncyText.muted),
      trailing: trailing,
      onTap: onTap,
    );
  }
}
