import 'package:material_ui/material_ui.dart';

import '../../controllers/device_actions.dart';
import '../../services/phone.dart';
import '../../utils/run_action.dart';
import '../brand_button.dart';
import '../section_card.dart';
import 'add_device_card.dart';

class AddDeviceCardState extends State<AddDeviceCard> {
  final TextEditingController _code = TextEditingController();
  bool _isSending = false;

  @override
  void dispose() {
    _code.dispose();
    super.dispose();
  }

  Future<void> _scan() async {
    final code = await Phone.scanCode();
    if (code == null || !mounted) return;
    _code.text = code;
    await _send();
  }

  Future<void> _send() async {
    if (_isSending || _code.text.trim().isEmpty) return;
    setState(() => _isSending = true);
    final worked = await runAction(
      context,
      () => widget.sync.addDevice(_code.text),
    );
    if (!mounted) return;
    if (worked) _code.clear();
    setState(() => _isSending = false);
  }

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'Add a device',
      child: Column(
        children: [
          TextField(
            controller: _code,
            autocorrect: false,
            onSubmitted: (_) => _send(),
            decoration: InputDecoration(
              labelText: 'Invite code of the other device',
              suffixIcon: IconButton(
                icon: const Icon(Icons.qr_code_scanner_rounded),
                tooltip: 'Scan a QR code',
                onPressed: _scan,
              ),
            ),
          ),
          const SizedBox(height: 12),
          BrandButton(
            label: 'Send request',
            loading: _isSending,
            onPressed: _send,
          ),
        ],
      ),
    );
  }
}
