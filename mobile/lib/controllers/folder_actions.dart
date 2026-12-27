import '../models/folder.dart';
import '../services/engine_client.dart';
import '../utils/folder_id.dart';
import '../utils/format.dart';
import 'sync_controller.dart';

extension FolderActions on SyncController {
  Future<void> addFolder(String path, {Folder? offered}) async {
    final name = offered?.label ?? baseName(path);
    final synced = await engine.list('/folders', Folder.fromJson);
    final id = offered?.id ?? newFolderId(name, synced);
    if (synced.any((folder) => folder.path == path || folder.id == id)) {
      throw EngineException('$name is already synced on this phone.');
    }
    await engine.send(
      'POST',
      '/folders',
      body: {'id': id, 'label': name, 'path': path, 'direction': 'sendreceive'},
    );
    await refresh();
  }

  Future<void> confirmFolder(Folder folder) async {
    final id = Uri.encodeComponent(folder.id);
    await engine.send('POST', '/folders/$id/confirm');
    await refresh();
  }

  Future<void> removeFolder(Folder folder) async {
    await engine.send('DELETE', '/folders/${Uri.encodeComponent(folder.id)}');
    await refresh();
  }
}
