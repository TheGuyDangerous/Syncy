import 'dart:convert';

import 'package:syncy/services/engine_client.dart';

const _host = '10.0.2.2';
const _codeStart = 'SYNCY1-';

final _desktop = EngineClient(
  baseUrl: 'http://$_host:23902',
  token: const String.fromEnvironment('DESKTOP_TOKEN'),
);

Future<String> desktopCode() async {
  final code = (await _desktop.object('/invite'))['code'] as String;
  final packed = base64Url.normalize(code.substring(_codeStart.length));
  final content = jsonDecode(utf8.decode(base64Url.decode(packed)));
  content['eps'] = ['$_host:23901'];
  final bytes = utf8.encode(jsonEncode(content));
  return _codeStart + base64Url.encode(bytes).replaceAll('=', '');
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
