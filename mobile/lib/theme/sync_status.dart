import 'package:material_ui/material_ui.dart';

enum SyncStatus {
  synced(Color(0xFF35C46A)),
  syncing(Color(0xFF5B8CFF)),
  pending(Color(0xFFF2A94E)),
  error(Color(0xFFF2555A)),
  paused(Color(0xFF8B93A7));

  final Color color;

  const SyncStatus(this.color);
}
