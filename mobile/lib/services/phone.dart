import 'package:flutter/services.dart';

class Phone {
  static const MethodChannel channel = MethodChannel('syncy/phone');

  static Future<Map<String, String>> engineOptions() async {
    return (await channel.invokeMapMethod<String, String>('engineOptions'))!;
  }

  static Future<bool> hasFileAccess() async {
    return await channel.invokeMethod<bool>('hasFileAccess') ?? false;
  }

  static Future<void> askFileAccess() => channel.invokeMethod('askFileAccess');

  static Future<String> storageFolder() async {
    return (await channel.invokeMethod<String>('storageFolder'))!;
  }

  static Future<String?> scanCode() => channel.invokeMethod('scanCode');

  static Future<Uint8List> drawCode(String code) async {
    return (await channel.invokeMethod<Uint8List>('drawCode', code))!;
  }
}
