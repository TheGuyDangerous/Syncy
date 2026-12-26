import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:syncy/widgets/about_card.dart';

void main() {
  testWidgets('shows the version the app was built with', (tester) async {
    await tester.pumpWidget(
      const MaterialApp(home: Scaffold(body: AboutCard())),
    );
    const version = String.fromEnvironment(
      'SYNCY_VERSION',
      defaultValue: 'dev',
    );
    expect(find.text('Version $version · Companion preview'), findsOneWidget);
  });
}
