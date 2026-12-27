import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../support/open_app.dart';
import '../support/stand_in_engine.dart';
import '../support/stand_in_phone.dart';

void main() {
  late StandInEngine engine;
  late StandInPhone phone;

  setUp(() {
    TestWidgetsFlutterBinding.ensureInitialized();
    engine = StandInEngine();
    phone = StandInPhone();
  });

  testWidgets('an invite code sends a request and shows the device', (
    tester,
  ) async {
    await openApp(tester, engine, tab: 'Devices');
    expect(find.text('No other devices yet.'), findsOneWidget);

    await tester.enterText(find.byType(TextField), ' SYNCY1-laptop ');
    await tester.tap(find.text('Send request'));
    await tester.pumpAndSettle();
    expect(engine.calls, ['POST /friends {"code":"SYNCY1-laptop"}']);
    expect(find.text('Request sent. Accept it on Laptop.'), findsOneWidget);
    expect(find.text('Invited'), findsOneWidget);

    engine.devices.single['trusted'] = true;
    engine.peers.add({
      'device_id': 'LAPTOPID',
      'last_seen': DateTime.now().toUtc().toIso8601String(),
    });
    await tester.pump(const Duration(seconds: 3));
    await tester.pumpAndSettle();
    expect(find.text('Online'), findsOneWidget);
  });

  testWidgets('a scanned code is sent at once', (tester) async {
    phone.scannedCode = 'SYNCY1-scanned';
    await openApp(tester, engine, tab: 'Devices');
    await tester.tap(find.byTooltip('Scan a QR code'));
    await tester.pumpAndSettle();
    expect(engine.calls, ['POST /friends {"code":"SYNCY1-scanned"}']);
  });

  testWidgets('a wrong code shows the reason and stays', (tester) async {
    engine.refusal = 'invite: not a Syncy invite code';
    await openApp(tester, engine, tab: 'Devices');
    await tester.enterText(find.byType(TextField), 'hello');
    await tester.tap(find.text('Send request'));
    await tester.pumpAndSettle();
    expect(find.text('Not a Syncy invite code.'), findsOneWidget);
    expect(find.text('hello'), findsOneWidget);
  });

  testWidgets('a request can be accepted', (tester) async {
    engine.requests.add({'from_id': 'TABLETID', 'name': 'Tablet'});
    await openApp(tester, engine, tab: 'Devices');
    await tester.tap(find.text('Accept'));
    await tester.pumpAndSettle();
    expect(engine.calls, ['POST /friend-requests/TABLETID/accept']);
    expect(find.text('Wants to connect'.toUpperCase()), findsNothing);
    expect(find.text('Away'), findsOneWidget);
  });

  testWidgets('the own code is shown as a picture', (tester) async {
    await openApp(tester, engine, tab: 'Devices');
    await tester.tap(find.text('Show QR code'));
    await tester.pumpAndSettle();
    expect(find.byType(Image), findsOneWidget);
    expect(phone.calls, contains('drawCode'));
  });
}
