import 'package:material_ui/material_ui.dart';

import 'page_header.dart';

class PageBody extends StatelessWidget {
  final String title;
  final String subtitle;
  final List<Widget> children;

  const PageBody({
    super.key,
    required this.title,
    required this.subtitle,
    required this.children,
  });

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.only(bottom: 32),
      children: [
        PageHeader(title: title, subtitle: subtitle),
        for (final child in children)
          Padding(
            padding: const EdgeInsets.fromLTRB(20, 4, 20, 12),
            child: child,
          ),
      ],
    );
  }
}
