import 'package:material_ui/material_ui.dart';

import '../../controllers/sync_controller.dart';
import '../../models/device.dart';
import 'offered_folders_card_state.dart';

class OfferedFoldersCard extends StatefulWidget {
  final SyncController sync;
  final Device device;

  const OfferedFoldersCard({
    super.key,
    required this.sync,
    required this.device,
  });

  @override
  State<OfferedFoldersCard> createState() => OfferedFoldersCardState();
}
