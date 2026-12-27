import 'package:material_ui/material_ui.dart';

import '../../controllers/sync_controller.dart';
import '../../widgets/devices/add_device_card.dart';
import '../../widgets/devices/devices_card.dart';
import '../../widgets/devices/invite_card.dart';
import '../../widgets/devices/requests_card.dart';
import '../../widgets/page_body.dart';

class DevicesScreen extends StatelessWidget {
  final SyncController sync;

  const DevicesScreen({super.key, required this.sync});

  @override
  Widget build(BuildContext context) {
    return PageBody(
      title: 'Devices',
      subtitle: 'Connect with an invite code',
      children: [
        if (sync.requests.isNotEmpty) RequestsCard(sync: sync),
        DevicesCard(sync: sync),
        AddDeviceCard(sync: sync),
        InviteCard(sync: sync),
      ],
    );
  }
}
