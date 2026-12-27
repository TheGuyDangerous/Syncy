import 'package:material_ui/material_ui.dart';

import '../theme/sync_status.dart';

class StatusDot extends StatelessWidget {
  final SyncStatus status;

  const StatusDot(this.status, {super.key});

  @override
  Widget build(BuildContext context) {
    return Container(
      width: 8,
      height: 8,
      decoration: BoxDecoration(color: status.color, shape: BoxShape.circle),
    );
  }
}
