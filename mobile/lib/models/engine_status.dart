import 'folder_sync.dart';

class EngineStatus {
  final String deviceId;
  final String portError;
  final List<FolderSync> syncs;
  final Map<String, DateTime?> lastSeen;

  const EngineStatus({
    required this.deviceId,
    required this.portError,
    required this.syncs,
    required this.lastSeen,
  });

  factory EngineStatus.fromJson(Map<String, dynamic> json) {
    final port = json['sync_port'] as Map<String, dynamic>;
    final syncs = json['syncs'] as List<dynamic>;
    final peers = json['peers'] as List<dynamic>;
    return EngineStatus(
      deviceId: json['device_id'] as String,
      portError: port['error'] as String? ?? '',
      syncs: [for (final sync in syncs) FolderSync.fromJson(sync)],
      lastSeen: {
        for (final peer in peers)
          peer['device_id'] as String: DateTime.tryParse(
            peer['last_seen'] as String? ?? '',
          ),
      },
    );
  }

  EngineStatus after(EngineStatus? earlier) {
    return EngineStatus(
      deviceId: deviceId,
      portError: portError,
      lastSeen: lastSeen,
      syncs: [
        for (final sync in syncs)
          if (sync.isComparing)
            earlier?.syncs.where(sync.continues).firstOrNull ?? sync
          else
            sync,
      ],
    );
  }

  bool isOnline(String deviceId) {
    final seen = lastSeen[deviceId];
    if (seen == null) return false;
    return DateTime.now().difference(seen) < const Duration(minutes: 5);
  }
}
