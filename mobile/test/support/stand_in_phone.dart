import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:syncy/services/phone.dart';

const _dot =
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==';

class StandInPhone {
  final List<String> calls = [];
  bool hasFileAccess = true;
  String storageFolder = '';
  String? scannedCode;

  StandInPhone() {
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(Phone.channel, _answer);
  }

  Future<Object?> _answer(MethodCall call) async {
    calls.add(call.method);
    return switch (call.method) {
      'hasFileAccess' => hasFileAccess,
      'storageFolder' => storageFolder,
      'scanCode' => scannedCode,
      'drawCode' => base64Decode(_dot),
      _ => null,
    };
  }
}
