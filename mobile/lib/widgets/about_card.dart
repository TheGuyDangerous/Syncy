import 'package:material_ui/material_ui.dart';

import '../theme/syncy_text.dart';
import 'brand_mark.dart';
import 'section_card.dart';

const String _appVersion = String.fromEnvironment(
  'SYNCY_VERSION',
  defaultValue: 'dev',
);

class AboutCard extends StatelessWidget {
  const AboutCard({super.key});

  @override
  Widget build(BuildContext context) {
    return const SectionCard(
      title: 'About',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              BrandMark(size: 40),
              SizedBox(width: 14),
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text('Syncy', style: SyncyText.cardTitle),
                  SizedBox(height: 2),
                  Text('Version $_appVersion', style: SyncyText.muted),
                ],
              ),
            ],
          ),
          SizedBox(height: 16),
          Text(
            'Syncy keeps folders the same on your devices. Files go straight from device to device.',
            style: SyncyText.muted,
          ),
        ],
      ),
    );
  }
}
