import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:syncy/services/engine_client.dart';

class StandInEngine {
  final List<String> calls = [];
  final List<Map<String, dynamic>> folders = [];
  final List<Map<String, dynamic>> devices = [];
  final List<Map<String, dynamic>> requests = [];
  final List<Map<String, dynamic>> conflicts = [];
  final List<Map<String, dynamic>> syncs = [];
  final List<Map<String, dynamic>> peers = [];
  final List<Map<String, dynamic>> offered = [];
  Map<String, dynamic> port = {'open': true, 'address': ':22067'};
  String? refusal;

  Future<EngineClient> start() async {
    return EngineClient(
      baseUrl: 'http://engine',
      token: 'secret',
      client: MockClient(_answer),
    );
  }

  Future<http.Response> _answer(http.Request request) async {
    if (request.headers['Authorization'] != 'Bearer secret') {
      return http.Response('{"error":"unauthorized"}', 401);
    }
    if (request.method == 'GET') return _json(_read(request.url.path));
    calls.add('${request.method} ${request.url.path} ${request.body}'.trim());
    if (refusal != null) return _json({'error': refusal}, 400);
    return _json(_change(request));
  }

  http.Response _json(Object? body, [int status = 200]) {
    return http.Response.bytes(utf8.encode(jsonEncode(body)), status);
  }

  Object? _read(String path) {
    return switch (path) {
      '/status' => {
        'device_id': 'PHONEID',
        'sync_port': port,
        'syncs': syncs,
        'peers': peers,
      },
      '/folders' => folders.isEmpty ? null : folders,
      '/devices' => devices,
      '/friend-requests' => requests,
      '/conflicts' => conflicts,
      '/invite' => {'code': 'SYNCY1-phone'},
      _ => offered,
    };
  }

  Object? _change(http.Request request) {
    final parts = request.url.pathSegments;
    final body = request.body.isEmpty ? null : jsonDecode(request.body);
    if (request.url.path == '/friends') {
      final laptop = {'id': 'LAPTOPID', 'name': 'Laptop', 'trusted': false};
      devices.add(laptop);
      return {'device': laptop, 'delivered': true};
    }
    if (request.url.path == '/folders') folders.add(body);
    if (parts.first == 'friend-requests') {
      final asked = requests.removeAt(0);
      if (parts.last == 'accept') {
        devices.add({'id': parts[1], 'name': asked['name'], 'trusted': true});
      }
    }
    if (request.method == 'DELETE') {
      (parts.first == 'folders' ? folders : devices).removeWhere(
        (item) => item['id'] == parts[1],
      );
    }
    return null;
  }
}
