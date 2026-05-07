import 'package:flutter/material.dart';
import 'package:screen_brightness/screen_brightness.dart';
import '../features/home/presentation/home_screen.dart';
import '../features/coupons/presentation/coupons_screen.dart';
import '../features/scanner/presentation/scanner_screen.dart';

class MainLayout extends StatefulWidget {
  const MainLayout({super.key});

  @override
  State<MainLayout> createState() => _MainLayoutState();
}

class _MainLayoutState extends State<MainLayout> {
  int _currentIndex = 0;

  final List<Widget> _screens = [
    const HomeScreen(),
    const CouponsScreen(),
    const ScannerScreen(),
  ];

  @override
  void dispose() {
    ScreenBrightness().resetApplicationScreenBrightness();
    super.dispose();
  }

  Future<void> _onTabTapped(int index) async {
    setState(() => _currentIndex = index);
    try {
      if (index == 1) {
        await ScreenBrightness().setApplicationScreenBrightness(1.0);
      } else {
        await ScreenBrightness().resetApplicationScreenBrightness();
      }
    } catch (e) {
      debugPrint('Failed to set screen brightness: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: IndexedStack(
        index: _currentIndex,
        children: _screens,
      ),
      bottomNavigationBar: BottomNavigationBar(
        backgroundColor: const Color(0xFF0A0A0A),
        selectedItemColor: const Color(0xFFC9A96E),
        unselectedItemColor: Colors.grey,
        currentIndex: _currentIndex,
        onTap: _onTabTapped,
        items: const [
          BottomNavigationBarItem(icon: Icon(Icons.home), label: 'Inicio'),
          BottomNavigationBarItem(icon: Icon(Icons.card_giftcard), label: 'Cupones'),
          BottomNavigationBarItem(icon: Icon(Icons.qr_code_scanner), label: 'Escanear'),
        ],
      ),
    );
  }
}
