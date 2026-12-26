import 'package:material_ui/material_ui.dart';

import '../services/engine_client.dart';

Future<bool> runAction(
  BuildContext context,
  Future<String?> Function() action,
) async {
  final messenger = ScaffoldMessenger.of(context);
  var worked = true;
  String? message;
  try {
    message = await action();
  } on EngineException catch (e) {
    worked = false;
    message = e.message;
  }
  if (message != null) {
    messenger.showSnackBar(SnackBar(content: Text(message)));
  }
  return worked;
}
