import 'package:flutter/widgets.dart';
import 'package:victoria_ui/victoria_ui.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  runApp(VictoriaApp(gateway: MethodChannelVictoriaGateway()));
}
