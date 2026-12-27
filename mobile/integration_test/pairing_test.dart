import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:syncy/app.dart';
import 'package:syncy/services/phone.dart';

import 'desktop.dart';
import 'wait.dart';

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  testWidgets('a phone and a desktop pair and exchange files', (tester) async {
    await waitFor(tester, Phone.hasFileAccess);
    final storage = await Phone.storageFolder();
    final notes = Directory('$storage/Documents/Notes');
    notes.createSync(recursive: true);
    File('${notes.path}/from phone.txt').writeAsStringSync('from the phone');

    await tester.pumpWidget(const SyncyApp());
    await waitForText(tester, 'Choose a folder');
    await tester.tap(find.text('Devices'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), await desktopCode());
    await tester.tap(find.text('Send request'));
    await waitForText(tester, 'Invited');
    await acceptOnDesktop();
    await waitForText(tester, 'Online');

    await tester.tap(find.text('Show QR code'));
    await waitFor(tester, () async => find.byType(Image).evaluate().isNotEmpty);
    await tester.tap(find.text('Close'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Folders'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Choose a folder'));
    await waitForText(tester, 'Documents');
    await tester.tap(find.text('Documents'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Notes'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Use Notes'));
    await waitForText(tester, 'Waiting');
    await takeFolderOnDesktop('notes');

    final arrived = File('${notes.path}/from desktop.txt');
    await waitFor(tester, () async => arrived.existsSync());
    expect(arrived.readAsStringSync().trim(), 'from the desktop');
    await waitForText(tester, 'Up to date');
    await waitFor(tester, desktopIsUpToDate);

    File('${notes.path}/seen.txt').writeAsStringSync('edit it now');
    await waitFor(tester, () async {
      return arrived.readAsStringSync().trim() == 'edited on the desktop';
    });
    final kept = Directory('${notes.path}/.syncy-versions').listSync().single;
    expect(File(kept.path).readAsStringSync().trim(), 'from the desktop');
  }, timeout: const Timeout(Duration(minutes: 10)));

  testWidgets('the access token stays and is stored sealed', (tester) async {
    final token = (await Phone.engineOptions())['token']!;
    expect((await Phone.engineOptions())['token'], token);
    final data = Directory('/data/data/com.sannidhya.syncy');
    final stored = File('${data.path}/shared_prefs/access-token.xml');
    expect(stored.readAsStringSync(), isNot(contains(token)));
  });
}
