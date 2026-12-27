import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

import '../support/open_app.dart';
import '../support/stand_in_engine.dart';
import '../support/stand_in_phone.dart';

void main() {
  late StandInEngine engine;
  late Directory storage;

  setUp(() {
    TestWidgetsFlutterBinding.ensureInitialized();
    engine = StandInEngine();
    storage = Directory.systemTemp.createTempSync('phone');
    Directory('${storage.path}/Documents/Notes').createSync(recursive: true);
    Directory('${storage.path}/Android').createSync();
    StandInPhone().storageFolder = storage.path;
  });

  tearDown(() => storage.deleteSync(recursive: true));

  Future<void> chooseNotes(WidgetTester tester) async {
    await tester.tap(find.text('Documents'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Notes'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Use Notes'));
    await tester.pumpAndSettle();
  }

  testWidgets('a chosen folder is added and listed', (tester) async {
    await openApp(tester, engine);
    await tester.tap(find.text('Choose a folder'));
    await tester.pumpAndSettle();
    expect(find.text('Android'), findsNothing);
    await chooseNotes(tester);
    final path = '${storage.path}/Documents/Notes';
    expect(engine.calls, [
      'POST /folders {"id":"notes","label":"Notes","path":"$path","direction":"sendreceive"}',
    ]);
    expect(find.text('Notes'), findsOneWidget);
    expect(find.text('Waiting'), findsOneWidget);

    await tester.pump(const Duration(seconds: 5));
    await tester.tap(find.text('Choose a folder'));
    await tester.pumpAndSettle();
    await chooseNotes(tester);
    expect(engine.calls, hasLength(1));
    expect(find.text('Notes is already synced on this phone.'), findsOneWidget);
  });

  testWidgets('a folder of another device gets a place here', (tester) async {
    engine.devices.add({'id': 'LAPTOPID', 'name': 'Laptop', 'trusted': true});
    engine.offered.add({'id': 'papers', 'label': 'Papers'});
    await openApp(tester, engine, tab: 'Devices');
    await tester.tap(find.text('Laptop'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Add'));
    await tester.pumpAndSettle();
    await chooseNotes(tester);
    expect(engine.folders.single['id'], 'papers');
    expect(engine.folders.single['path'], '${storage.path}/Documents/Notes');
    expect(find.text('Synced on this phone'), findsOneWidget);
  });

  testWidgets('a replaced folder goes on when it is confirmed', (tester) async {
    engine.folders.add({'id': 'notes', 'label': 'Notes', 'path': '/n'});
    engine.syncs.add({
      'folder_id': 'notes',
      'state': 'failed',
      'last_error':
          'cannot read the folder: /n is not the folder that was added',
    });
    await openApp(tester, engine);
    await tester.tap(find.text('This is the right folder'));
    await tester.pumpAndSettle();
    expect(engine.calls, ['POST /folders/notes/confirm']);
  });

  testWidgets('a folder is removed only after a question', (tester) async {
    engine.folders.add({'id': 'notes', 'label': 'Notes', 'path': '/n'});
    await openApp(tester, engine);
    await tester.tap(find.byTooltip('Stop syncing Notes'));
    await tester.pumpAndSettle();
    expect(engine.calls, isEmpty);
    await tester.tap(find.text('Stop syncing'));
    await tester.pumpAndSettle();
    expect(engine.calls, ['DELETE /folders/notes']);
  });
}
