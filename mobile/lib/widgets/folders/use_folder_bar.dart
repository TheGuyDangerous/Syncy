import 'package:material_ui/material_ui.dart';

import '../../theme/syncy_text.dart';
import '../../utils/format.dart';
import '../brand_button.dart';

class UseFolderBar extends StatelessWidget {
  final String? path;
  final VoidCallback onUse;

  const UseFolderBar({super.key, required this.path, required this.onUse});

  @override
  Widget build(BuildContext context) {
    final folder = path;

    return SafeArea(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              folder == null
                  ? 'Open the folder you want to use, or make a new one.'
                  : 'Everything in $folder is synced, also what is already '
                        'in it.',
              style: SyncyText.muted,
            ),
            const SizedBox(height: 12),
            BrandButton(
              label: folder == null ? 'Use folder' : 'Use ${baseName(folder)}',
              onPressed: folder == null ? null : onUse,
            ),
          ],
        ),
      ),
    );
  }
}
