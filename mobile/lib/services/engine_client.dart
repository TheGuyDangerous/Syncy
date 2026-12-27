import 'dart:convert';

import 'package:http/http.dart' as http;

import '../utils/format.dart';

class EngineException implements Exception {
  final String message;

  const EngineException(this.message);

  @override
  String toString() => message;
}

class EngineClient {
  final String baseUrl;
  final String token;
  final http.Client _client;

  EngineClient({
    required this.baseUrl,
    required this.token,
    http.Client? client,
  }) : _client = client ?? http.Client();

  static const Duration _timeout = Duration(seconds: 40);

  Future<Map<String, dynamic>> object(String path) async {
    return await send('GET', path) as Map<String, dynamic>;
  }

  Future<List<T>> list<T>(
    String path,
    T Function(Map<String, dynamic>) parse,
  ) async {
    final items = await send('GET', path) as List<dynamic>? ?? const [];
    return [for (final item in items) parse(item as Map<String, dynamic>)];
  }

  Future<dynamic> send(String method, String path, {Object? body}) async {
    final request = http.Request(method, Uri.parse('$baseUrl$path'))
      ..headers['Authorization'] = 'Bearer $token';
    if (body != null) request.body = jsonEncode(body);
    final http.Response response;
    try {
      final stream = await _client.send(request).timeout(_timeout);
      response = await http.Response.fromStream(stream).timeout(_timeout);
    } catch (_) {
      throw const EngineException('The sync engine does not answer.');
    }
    final text = utf8.decode(response.bodyBytes);
    final answer = text.isEmpty ? null : jsonDecode(text);
    if (response.statusCode >= 400) {
      throw EngineException(plainReason(answer['error'] as String));
    }
    return answer;
  }

  void close() => _client.close();
}
