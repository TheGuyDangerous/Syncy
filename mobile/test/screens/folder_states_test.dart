import 'package:flutter_test/flutter_test.dart';

import '../support/open_app.dart';
import '../support/stand_in_engine.dart';
import '../support/stand_in_phone.dart';

void main() {
  testWidgets('the folder list follows the engine', (tester) async {
    StandInPhone();
    final engine = StandInEngine();
    engine.folders.add({'id': 'notes', 'label': 'Notes', 'path': '/n'});
    Future<void> report(Map<String, dynamic> sync) async {
      engine.syncs
        ..clear()
        ..add({'folder_id': 'notes', 'device_id': 'L', ...sync});
      await tester.pump(const Duration(seconds: 3));
      await tester.pumpAndSettle();
    }

    await openApp(tester, engine);
    await report({'state': 'idle'});
    expect(find.text('Waiting'), findsOneWidget);

    await report({'state': 'syncing', 'files_left': 2, 'bytes_left': 2048});
    expect(find.text('Syncing'), findsOneWidget);
    expect(find.textContaining('2 files left, 2.0 KB'), findsOneWidget);

    engine.conflicts.add({'folder_id': 'notes', 'path': 'a.copy.txt'});
    final now = DateTime.now().toUtc().toIso8601String();
    await report({'state': 'up_to_date', 'last_success': now});
    expect(find.text('Up to date'), findsOneWidget);
    expect(find.text('a.copy.txt'), findsOneWidget);

    await report({'state': 'syncing', 'last_success': now});
    expect(find.text('Up to date'), findsOneWidget);

    await report({
      'state': 'waiting',
      'last_success': now,
      'waiting_for': 'film.mov',
    });
    expect(find.text('Waiting'), findsOneWidget);
    expect(find.textContaining('film.mov is still being'), findsOneWidget);

    await report({
      'state': 'idle',
      'last_success': now,
      'last_error': 'session: folder is not shared by the other device',
    });
    expect(find.text('Up to date'), findsNothing);
    expect(find.textContaining('Add this folder on the other'), findsOneWidget);

    await report({'state': 'failed', 'last_error': 'session: disk is full'});
    expect(find.text('Failed'), findsOneWidget);
    expect(find.textContaining('Disk is full.'), findsOneWidget);
  });
}
