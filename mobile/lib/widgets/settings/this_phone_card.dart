import 'package:material_ui/material_ui.dart';

import '../../theme/syncy_text.dart';
import '../section_card.dart';

class ThisPhoneCard extends StatelessWidget {
  final String deviceId;

  const ThisPhoneCard({super.key, required this.deviceId});

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'This phone',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text('Device ID', style: SyncyText.muted),
          const SizedBox(height: 4),
          SelectableText(deviceId, style: SyncyText.monoStrong),
        ],
      ),
    );
  }
}
