import '../models/device.dart';
import '../models/folder.dart';
import '../models/friend_request.dart';
import 'sync_controller.dart';

extension DeviceActions on SyncController {
  Future<String> inviteCode() async {
    return (await engine.object('/invite'))['code'] as String;
  }

  Future<String> addDevice(String code) async {
    final answer = await engine.send(
      'POST',
      '/friends',
      body: {'code': code.trim()},
    );
    final device = Device.fromJson(answer['device'] as Map<String, dynamic>);
    await refresh();
    if (device.trusted) return 'You are connected with ${device.name}.';
    if (answer['delivered'] == true) {
      return 'Request sent. Accept it on ${device.name}.';
    }
    return '${device.name} cannot be reached now. Syncy keeps trying.';
  }

  Future<void> accept(FriendRequest request) async {
    await engine.send('POST', '/friend-requests/${request.fromId}/accept');
    await refresh();
  }

  Future<void> ignore(FriendRequest request) async {
    await engine.send('POST', '/friend-requests/${request.fromId}/reject');
    await refresh();
  }

  Future<void> removeDevice(Device device) async {
    await engine.send('DELETE', '/devices/${device.id}');
    await refresh();
  }

  Future<List<Folder>> offeredFolders(Device device) {
    return engine.list('/friends/${device.id}/folders', Folder.fromJson);
  }
}
