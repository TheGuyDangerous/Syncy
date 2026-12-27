import '../theme/sync_status.dart';
import '../utils/format.dart';
import 'folder.dart';
import 'folder_sync.dart';

class FolderState {
  final SyncStatus status;
  final String label;
  final String detail;

  const FolderState(this.status, this.label, [this.detail = '']);

  bool get isReplaced => detail.contains('is not the folder that was added');

  factory FolderState.of(Folder folder, List<FolderSync> all) {
    if (folder.paused) return const FolderState(SyncStatus.paused, 'Paused');
    final syncs = all.where((sync) => sync.folderId == folder.id).toList();
    final failed = syncs.where((sync) => sync.state == 'failed').firstOrNull;
    if (failed != null) {
      return FolderState(
        SyncStatus.error,
        'Failed',
        plainReason(failed.lastError),
      );
    }
    final running = syncs.where((sync) => sync.state == 'syncing').toList();
    if (running.isNotEmpty) return _progress(running);
    final waiting = syncs.where((sync) => sync.state == 'waiting').firstOrNull;
    if (waiting != null) {
      final reason = '${waiting.waitingFor} is still being written';
      return FolderState(SyncStatus.pending, 'Waiting', reason);
    }
    final done = syncs.where((sync) => sync.state == 'up_to_date');
    final times = [for (final sync in done) ?sync.lastSuccess]..sort();
    if (times.isNotEmpty) {
      final time = timeAgo(times.last);
      return FolderState(SyncStatus.synced, 'Up to date', 'Last sync $time');
    }
    return FolderState(SyncStatus.pending, 'Waiting', _reason(syncs));
  }
}

FolderState _progress(List<FolderSync> running) {
  final files = running.fold(0, (sum, sync) => sum + sync.filesLeft);
  final bytes = running.fold(0, (sum, sync) => sum + sync.bytesLeft);
  if (files == 0) return const FolderState(SyncStatus.syncing, 'Checking');
  final left = '${count(files, 'file')} left, ${formatBytes(bytes)}';
  return FolderState(SyncStatus.syncing, 'Syncing', left);
}

String _reason(List<FolderSync> syncs) {
  if (syncs.every((sync) => sync.deviceId.isEmpty)) {
    return 'Connect a device under Devices';
  }
  if (syncs.every((sync) => sync.lastError.isNotEmpty)) {
    return 'Add this folder on the other device too';
  }
  return 'The other device has not been reached yet';
}
