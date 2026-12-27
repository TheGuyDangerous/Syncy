import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

Future<void> waitFor(WidgetTester tester, Future<bool> Function() done) async {
  final end = DateTime.now().add(const Duration(minutes: 3));
  while (!await done()) {
    if (DateTime.now().isAfter(end)) {
      final texts = find.byType(Text).evaluate().map((e) => '${e.widget}');
      fail('Waited too long. On the screen: ${texts.join(' | ')}');
    }
    await tester.pump(const Duration(milliseconds: 500));
  }
}

Future<void> waitForText(WidgetTester tester, String text) {
  return waitFor(tester, () async => find.text(text).evaluate().isNotEmpty);
}
