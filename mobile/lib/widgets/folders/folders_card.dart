import 'package:material_ui/material_ui.dart';

import '../../controllers/sync_controller.dart';
import '../../theme/syncy_text.dart';
import '../section_card.dart';
import 'folder_tile.dart';

class FoldersCard extends StatelessWidget {
  final SyncController sync;

  const FoldersCard({super.key, required this.sync});

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'On this phone',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (sync.folders.isEmpty)
            Text(
              sync.status == null
                  ? 'Asking the sync engine…'
                  : 'No folders yet. Choose one to sync it with your other '
                        'devices.',
              style: SyncyText.muted,
            ),
          for (final folder in sync.folders)
            FolderTile(sync: sync, folder: folder),
        ],
      ),
    );
  }
}
