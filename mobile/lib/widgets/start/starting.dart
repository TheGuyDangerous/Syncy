import 'package:material_ui/material_ui.dart';

import '../brand_mark.dart';

class Starting extends StatelessWidget {
  const Starting({super.key});

  @override
  Widget build(BuildContext context) {
    return const Scaffold(body: Center(child: BrandMark(size: 64)));
  }
}
