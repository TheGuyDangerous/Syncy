import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:syncy/app.dart';
import 'package:syncy/services/engine_client.dart';

import '../support/open_app.dart';
import '../support/stand_in_engine.dart';
import '../support/stand_in_phone.dart';

void main() {
  testWidgets('the engine starts only once Syncy may open the files', (
    tester,
  ) async {
    final phone = StandInPhone()..hasFileAccess = false;
    final engine = StandInEngine();
    var starts = 0;
    await tester.pumpWidget(
      SyncyApp(
        startEngine: () {
          starts++;
          return engine.start();
        },
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Let Syncy open your files'), findsOneWidget);
    expect(starts, 0);

    await tester.tap(find.text('Allow access'));
    expect(phone.calls, contains('askFileAccess'));
    phone.hasFileAccess = true;
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
    await tester.pumpAndSettle();
    expect(find.text('Choose a folder'), findsOneWidget);
    expect(starts, 1);
  });

  testWidgets('a failed start shows the reason and can be repeated', (
    tester,
  ) async {
    StandInPhone();
    final engine = StandInEngine();
    var fails = true;
    await tester.pumpWidget(
      SyncyApp(
        startEngine: () {
          if (fails) throw const EngineException('No space left.');
          return engine.start();
        },
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('No space left.'), findsOneWidget);

    fails = false;
    await tester.tap(find.text('Try again'));
    await tester.pumpAndSettle();
    expect(find.text('Choose a folder'), findsOneWidget);
  });

  testWidgets('a taken sync port is shown', (tester) async {
    StandInPhone();
    final engine = StandInEngine()
      ..port = {'open': false, 'error': 'address already in use'};
    await openApp(tester, engine);
    expect(
      find.text('Sync is stopped. Address already in use.'),
      findsOneWidget,
    );
  });
}
