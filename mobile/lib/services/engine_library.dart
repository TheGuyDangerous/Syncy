import 'dart:convert';
import 'dart:ffi';
import 'dart:isolate';

import 'package:ffi/ffi.dart';

import 'engine_client.dart';
import 'phone.dart';

Future<EngineClient> startEngineOnPhone() async {
  return startEngineLibrary('libsyncy.so', await Phone.engineOptions());
}

Future<EngineClient> startEngineLibrary(
  String library,
  Map<String, String> options,
) async {
  final text = jsonEncode(options);
  final answer = await Isolate.run(() => _start(library, text));
  final result = jsonDecode(answer) as Map<String, dynamic>;
  final error = result['error'] as String?;
  if (error != null) throw EngineException(error);
  return EngineClient(
    baseUrl: 'http://${result['api']}',
    token: options['token']!,
  );
}

String _start(String path, String options) {
  final library = DynamicLibrary.open(path);
  final start = library
      .lookupFunction<
        Pointer<Utf8> Function(Pointer<Utf8>),
        Pointer<Utf8> Function(Pointer<Utf8>)
      >('SyncyStart');
  final free = library
      .lookupFunction<
        Void Function(Pointer<Utf8>),
        void Function(Pointer<Utf8>)
      >('SyncyFree');
  final given = options.toNativeUtf8();
  final answer = start(given);
  malloc.free(given);
  final text = answer.toDartString();
  free(answer);
  return text;
}
