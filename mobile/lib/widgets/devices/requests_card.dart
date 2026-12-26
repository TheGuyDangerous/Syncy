import 'package:material_ui/material_ui.dart';

import '../../controllers/device_actions.dart';
import '../../controllers/sync_controller.dart';
import '../../utils/run_action.dart';
import '../section_card.dart';
import 'request_tile.dart';

class RequestsCard extends StatelessWidget {
  final SyncController sync;

  const RequestsCard({super.key, required this.sync});

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'Wants to connect',
      child: Column(
        children: [
          for (final request in sync.requests)
            RequestTile(
              request: request,
              onAccept: () => runAction(context, () async {
                await sync.accept(request);
                return 'You are connected with ${request.name}.';
              }),
              onIgnore: () => runAction(context, () async {
                await sync.ignore(request);
                return null;
              }),
            ),
        ],
      ),
    );
  }
}
