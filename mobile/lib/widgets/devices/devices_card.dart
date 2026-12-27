import 'package:material_ui/material_ui.dart';

import '../../controllers/sync_controller.dart';
import '../../theme/syncy_text.dart';
import '../section_card.dart';
import 'device_tile.dart';

class DevicesCard extends StatelessWidget {
  final SyncController sync;

  const DevicesCard({super.key, required this.sync});

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'Your devices',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (sync.devices.isEmpty)
            Text(
              sync.status == null
                  ? 'Asking the sync engine…'
                  : 'No other devices yet.',
              style: SyncyText.muted,
            ),
          for (final device in sync.devices)
            DeviceTile(sync: sync, device: device),
        ],
      ),
    );
  }
}
