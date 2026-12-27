import 'package:material_ui/material_ui.dart';

import '../../controllers/sync_controller.dart';
import 'add_device_card_state.dart';

class AddDeviceCard extends StatefulWidget {
  final SyncController sync;

  const AddDeviceCard({super.key, required this.sync});

  @override
  State<AddDeviceCard> createState() => AddDeviceCardState();
}
