import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:syncy/app.dart';

import 'stand_in_engine.dart';

Future<void> openApp(
  WidgetTester tester,
  StandInEngine engine, {
  String? tab,
}) async {
  tester.view.physicalSize = const Size(1080, 2400);
  tester.view.devicePixelRatio = 2.5;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(SyncyApp(startEngine: engine.start));
  await tester.pumpAndSettle();
  if (tab == null) return;
  await tester.tap(find.text(tab).last);
  await tester.pumpAndSettle();
}
