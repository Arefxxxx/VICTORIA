import 'package:flutter/material.dart';

import 'capability.dart';
import 'monitoring_controller.dart';
import 'screens.dart';
import 'speed_test_service.dart';
import 'theme.dart';

/// Root widget mounted by every platform shell.
///
/// Lifecycle enforcement lives here: monitoring starts when the app is
/// resumed/open and stops on inactive/paused/detached. There is no
/// background execution path anywhere in the shared UI.
class VictoriaApp extends StatefulWidget {
  const VictoriaApp({
    super.key,
    required this.gateway,
    this.speedTestRunner,
    this.controllerFactory,
    this.initialTheme = AppThemeKind.blue,
  });

  final VictoriaPlatformGateway gateway;

  /// Test seam: production builds pass null and use [SpeedTestService].
  final MonitoringController Function()? controllerFactory;
  final SpeedTestRunner? speedTestRunner;

  final AppThemeKind initialTheme;

  @override
  State<VictoriaApp> createState() => _VictoriaAppState();
}

class _VictoriaAppState extends State<VictoriaApp> with WidgetsBindingObserver {
  late final MonitoringController _controller;
  AppThemeKind _themeKind = AppThemeKind.blue;
  int _desktopIndex = 0;
  int _mobileIndex = 0;
  bool _isDesktop = false;

  @override
  void initState() {
    super.initState();
    _themeKind = widget.initialTheme;
    _controller = widget.controllerFactory != null
        ? widget.controllerFactory!()
        : MonitoringController(
            gateway: widget.gateway,
            speedTestRunner: widget.speedTestRunner,
          );
    WidgetsBinding.instance.addObserver(this);
    // The user opened the app: foreground monitoring may begin.
    _controller.start();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    switch (state) {
      case AppLifecycleState.resumed:
        _controller.start();
        break;
      case AppLifecycleState.inactive:
      case AppLifecycleState.paused:
      case AppLifecycleState.detached:
      case AppLifecycleState.hidden:
        _controller.stop();
        break;
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _controller.dispose();
    super.dispose();
  }

  void _go(int index) {
    setState(() {
      if (_isDesktop) {
        _desktopIndex = index;
      } else {
        _mobileIndex = index;
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final palette = VictoriaPalette.of(_themeKind);
    return MaterialApp(
      title: 'VICTORIA',
      debugShowCheckedModeBanner: false,
      theme: buildVictoriaTheme(palette),
      home: LayoutBuilder(
        builder: (context, constraints) {
          _isDesktop = constraints.maxWidth >= 900;
          final home = HomeScreen(
            controller: _controller,
            gateway: widget.gateway,
            onOpenUsage: () => _go(_isDesktop ? 2 : 1),
            onOpenNetwork: () => _go(_isDesktop ? 3 : 2),
          );
          final usage = UsageScreen(
            controller: _controller,
            gateway: widget.gateway,
          );
          final network = NetworkScreen(controller: _controller);
          final speed = SpeedTestScreen(controller: _controller);
          final settings = SettingsScreen(
            themeKind: _themeKind,
            onThemeChanged: (k) => setState(() => _themeKind = k),
          );

          if (_isDesktop) {
            final apps = ApplicationsScreen(gateway: widget.gateway);
            final pages = [home, apps, usage, network, speed, settings];
            const labels = [
              'Home',
              'Applications',
              'Usage',
              'Network',
              'Speed Test',
              'Settings'
            ];
            const icons = [
              Icons.home_outlined,
              Icons.apps,
              Icons.pie_chart_outline,
              Icons.network_check,
              Icons.speed,
              Icons.settings_outlined,
            ];
            return Scaffold(
              body: Row(
                children: [
                  NavigationRail(
                    extended: true,
                    labelType: NavigationRailLabelType.none,
                    selectedIndex: _desktopIndex,
                    onDestinationSelected: _go,
                    leading: const Padding(
                      padding: EdgeInsets.symmetric(vertical: 18),
                      child: Text('VICTORIA',
                          style: TextStyle(
                              fontWeight: FontWeight.w700, letterSpacing: 3)),
                    ),
                    destinations: [
                      for (var i = 0; i < labels.length; i++)
                        NavigationRailDestination(
                          icon: Icon(icons[i]),
                          label: Text(labels[i]),
                        ),
                    ],
                  ),
                  const VerticalDivider(width: 1),
                  Expanded(
                      child:
                          IndexedStack(index: _desktopIndex, children: pages)),
                ],
              ),
            );
          }

          final pages = [home, usage, network, speed, settings];
          return Scaffold(
            body: IndexedStack(index: _mobileIndex, children: pages),
            bottomNavigationBar: NavigationBar(
              selectedIndex: _mobileIndex,
              onDestinationSelected: _go,
              destinations: const [
                NavigationDestination(
                    icon: Icon(Icons.home_outlined), label: 'Home'),
                NavigationDestination(
                    icon: Icon(Icons.pie_chart_outline), label: 'Usage'),
                NavigationDestination(
                    icon: Icon(Icons.network_check), label: 'Network'),
                NavigationDestination(
                    icon: Icon(Icons.speed), label: 'Speed Test'),
                NavigationDestination(
                    icon: Icon(Icons.settings_outlined), label: 'Settings'),
              ],
            ),
          );
        },
      ),
    );
  }
}
