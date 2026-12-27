import 'package:material_ui/material_ui.dart';

import '../../controllers/sync_controller.dart';
import '../../widgets/about_card.dart';
import '../../widgets/page_body.dart';
import '../../widgets/settings/this_phone_card.dart';

class SettingsScreen extends StatelessWidget {
  final SyncController sync;

  const SettingsScreen({super.key, required this.sync});

  @override
  Widget build(BuildContext context) {
    return PageBody(
      title: 'Settings',
      subtitle: 'This phone and this app',
      children: [
        ThisPhoneCard(deviceId: sync.status?.deviceId ?? ''),
        const AboutCard(),
      ],
    );
  }
}
