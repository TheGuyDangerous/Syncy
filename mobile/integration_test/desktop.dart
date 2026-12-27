import 'package:syncy/services/engine_client.dart';

final _desktop = EngineClient(
  baseUrl: 'http://10.0.2.2:23902',
  token: const String.fromEnvironment('DESKTOP_TOKEN'),
);

Future<String> desktopCode() async {
  return (await _desktop.object('/invite'))['code'] as String;
}

Future<void> acceptOnDesktop() async {
  final requests = await _desktop.list('/friend-requests', (json) => json);
  final phone = requests.single['from_id'];
  await _desktop.send('POST', '/friend-requests/$phone/accept');
}

Future<void> takeFolderOnDesktop(String id) {
  return _desktop.send(
    'POST',
    '/folders',
    body: {'id': id, 'path': const String.fromEnvironment('DESKTOP_FOLDER')},
  );
}

Future<bool> desktopIsUpToDate() async {
  final syncs = (await _desktop.object('/status'))['syncs'] as List<dynamic>;
  return syncs.any((sync) => sync['state'] == 'up_to_date');
}
