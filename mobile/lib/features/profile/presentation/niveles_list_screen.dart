import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../../../core/network/providers.dart';

class NivelesListScreen extends ConsumerWidget {
  const NivelesListScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final tiersAsync = ref.watch(tiersProvider);
    final customerAsync = ref.watch(customerProvider);

    return Scaffold(
      backgroundColor: const Color(0xFF0A0A0A),
      appBar: AppBar(
        title: const Text('Niveles'),
        backgroundColor: Colors.transparent,
      ),
      body: tiersAsync.when(
        loading: () => const Center(child: CircularProgressIndicator(color: Color(0xFFC9A96E))),
        error: (err, _) => Center(child: Text('Error: $err')),
        data: (tiersList) {
          final cust = customerAsync.value;
          final tierId = cust != null ? cust['tier_id'] : null;

          return ListView.separated(
            padding: const EdgeInsets.all(16),
            itemCount: tiersList.length,
            separatorBuilder: (c, i) => const SizedBox(height: 16),
            itemBuilder: (context, index) {
              final tier = tiersList[index];
              final isCurrent = tierId == tier['id'];
              
              return Container(
                padding: const EdgeInsets.all(24),
                decoration: BoxDecoration(
                  color: isCurrent ? const Color(0xFF2A2010) : const Color(0xFF1A1A1A),
                  borderRadius: BorderRadius.circular(16),
                  border: Border.all(
                    color: isCurrent ? const Color(0xFFC9A96E) : const Color(0xFF333333),
                  ),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (tier['image_url'] != null && tier['image_url']['Valid'] == true) ...[
                      Center(
                        child: Image.network(
                          tier['image_url']['String'],
                          height: 120,
                          errorBuilder: (c, e, s) => const Icon(Icons.broken_image, size: 64, color: Colors.grey),
                        ),
                      ),
                      const SizedBox(height: 16),
                    ],
                    Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        Text(
                          tier['name'] ?? '',
                          style: TextStyle(
                            color: isCurrent ? const Color(0xFFC9A96E) : Colors.white,
                            fontSize: 20,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                        if (isCurrent)
                          const Text('ACTUAL', style: TextStyle(color: Color(0xFFC9A96E), fontSize: 12, fontWeight: FontWeight.bold)),
                      ],
                    ),
                    const SizedBox(height: 8),
                    Text('Requisito: ${tier['required_points']} pts', style: const TextStyle(color: Colors.grey)),
                  ],
                ),
              );
            },
          );
        },
      ),
    );
  }
}

