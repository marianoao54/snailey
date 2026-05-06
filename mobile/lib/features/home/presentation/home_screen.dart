import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import '../../qr/presentation/live_qr_generator.dart';
import '../../../core/network/providers.dart';

class HomeScreen extends ConsumerStatefulWidget {
  const HomeScreen({super.key});

  @override
  ConsumerState<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends ConsumerState<HomeScreen> {
  @override
  void initState() {
    super.initState();
    _registerFCM();
  }

  Future<void> _registerFCM() async {
    try {
      await Firebase.initializeApp();
      final token = await FirebaseMessaging.instance.getToken();
      if (token != null) {
        final api = ref.read(apiClientProvider);
        await api.updateFcmToken('', {'fcm_token': token});
      }
    } catch (e) {
      debugPrint('FCM init failed: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    final customerAsync = ref.watch(customerProvider);
    final tiersAsync = ref.watch(tiersProvider);

    return Scaffold(
      backgroundColor: const Color(0xFF0A0A0A),
      appBar: AppBar(
        title: customerAsync.when(
          data: (cust) => Text('Hola, ${cust?['first_name'] ?? ''}'),
          loading: () => const Text('Hola...'),
          error: (err, stack) => const Text('Error'),
        ),
        backgroundColor: Colors.transparent,
        elevation: 0,
        actions: [
          IconButton(
            icon: const Icon(Icons.person, color: Color(0xFFC9A96E)),
            onPressed: () => context.push('/profile'),
          ),
        ],
      ),
      body: customerAsync.when(
        loading: () => const Center(child: CircularProgressIndicator(color: Color(0xFFC9A96E))),
        error: (err, _) => Center(child: Text('Error: $err')),
        data: (cust) {
          if (cust == null) return const SizedBox();

          return tiersAsync.when(
            loading: () => const Center(child: CircularProgressIndicator(color: Color(0xFFC9A96E))),
            error: (err, _) => Center(child: Text('Error: $err')),
            data: (tiersList) {
              int currentPoints = cust['current_points'] ?? 0;
              String currentTierName = "THE CLASSIC";
              String? currentTierImageUrl;
              int nextTierPoints = 50000;

              if (tiersList.isNotEmpty) {
                // Find current tier
                final tierId = cust['tier_id'];
                if (tierId != null) {
                  final t = tiersList.firstWhere((x) => x['id'] == tierId, orElse: () => null);
                  if (t != null) {
                    currentTierName = t['name'];
                    if (t['image_url'] != null && t['image_url']['Valid'] == true) {
                      currentTierImageUrl = t['image_url']['String'];
                    }
                  }
                }

                // Find next tier points
                // Assuming tiers are sorted by required_points ASC
                for (var t in tiersList) {
                  if ((t['required_points'] ?? 0) > currentPoints) {
                    nextTierPoints = t['required_points'];
                    break;
                  }
                }
                // If max tier, just max it out
                if (currentPoints >= nextTierPoints) nextTierPoints = currentPoints;
              }

              double progress = nextTierPoints > 0 ? (currentPoints / nextTierPoints) : 1.0;
              if (progress > 1.0) progress = 1.0;

              return SingleChildScrollView(
                child: Padding(
                  padding: const EdgeInsets.all(24.0),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      const Text('Tu Nivel Actual', style: TextStyle(color: Colors.grey, fontSize: 14)),
                      const SizedBox(height: 8),
                      if (currentTierImageUrl != null)
                        Center(
                          child: Image.network(
                            currentTierImageUrl,
                            height: 150,
                            errorBuilder: (c, e, s) => const SizedBox(),
                          ),
                        ),
                      const SizedBox(height: 16),
                      Text(
                        currentTierName,
                        style: const TextStyle(
                          color: Color(0xFFC9A96E),
                          fontSize: 32,
                          fontWeight: FontWeight.bold,
                          letterSpacing: 2,
                        ),
                      ),
                      const SizedBox(height: 32),
                      const Text('Progreso hacia el próximo nivel', style: TextStyle(color: Colors.white)),
                      const SizedBox(height: 12),
                      LinearProgressIndicator(
                        value: progress,
                        backgroundColor: const Color(0xFF1A1A1A),
                        color: const Color(0xFFC9A96E),
                        minHeight: 8,
                      ),
                      const SizedBox(height: 12),
                      Row(
                        mainAxisAlignment: MainAxisAlignment.spaceBetween,
                        children: [
                          Text('$currentPoints pts', style: const TextStyle(color: Color(0xFFC9A96E), fontWeight: FontWeight.bold)),
                          Text('$nextTierPoints pts', style: const TextStyle(color: Colors.grey)),
                        ],
                      ),
                      const SizedBox(height: 48),
                      // Live QR Generator fetches token internally now
                      const LiveQrGenerator(),
                    ],
                  ),
                ),
              );
            },
          );
        },
      ),
    );
  }
}
