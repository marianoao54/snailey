import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:qr_flutter/qr_flutter.dart';
import '../../../core/network/providers.dart';

class LiveQrGenerator extends ConsumerStatefulWidget {
  const LiveQrGenerator({super.key});

  @override
  ConsumerState<LiveQrGenerator> createState() => _LiveQrGeneratorState();
}

class _LiveQrGeneratorState extends ConsumerState<LiveQrGenerator> {
  late Timer _timer;
  int _secondsLeft = 30;

  @override
  void initState() {
    super.initState();
    _startTimer();
  }

  void _startTimer() {
    _timer = Timer.periodic(const Duration(seconds: 1), (timer) {
      if (_secondsLeft > 0) {
        setState(() {
          _secondsLeft--;
        });
      } else {
        ref.invalidate(qrTokenProvider);
        setState(() {
          _secondsLeft = 30;
        });
      }
    });
  }

  @override
  void dispose() {
    _timer.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final qrTokenAsync = ref.watch(qrTokenProvider);

    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(24),
      decoration: BoxDecoration(
        color: const Color(0xFF1A1A1A),
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: const Color(0xFF333333)),
      ),
      child: Column(
        children: [
          Container(
            width: 232,
            height: 232,
            padding: const EdgeInsets.all(16),
            decoration: BoxDecoration(color: Colors.white, borderRadius: BorderRadius.circular(8)),
            child: qrTokenAsync.when(
              loading: () => const Center(child: CircularProgressIndicator(color: Color(0xFFC9A96E))),
              error: (err, _) => const Center(child: Icon(Icons.error, color: Colors.red)),
              data: (data) {
                if (data == null) return const Center(child: Text('No token', style: TextStyle(color: Colors.black)));
                return QrImageView(
                  data: data['qr_token'] ?? '',
                  version: QrVersions.auto,
                  size: 200.0,
                  gapless: false,
                );
              },
            ),
          ),
          const SizedBox(height: 24),
          const Text('Mi QR Code', style: TextStyle(color: Colors.white, fontSize: 18, fontWeight: FontWeight.bold)),
          const SizedBox(height: 8),
          const Text('Mostrá este código en la barra', style: TextStyle(color: Colors.grey, fontSize: 14)),
          const SizedBox(height: 16),
          Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              SizedBox(
                width: 16,
                height: 16,
                child: CircularProgressIndicator(
                  value: _secondsLeft / 30,
                  strokeWidth: 2,
                  color: const Color(0xFFC9A96E),
                  backgroundColor: const Color(0xFF333333),
                ),
              ),
              const SizedBox(width: 8),
              Text(
                'Actualizando en $_secondsLeft s',
                style: const TextStyle(color: Color(0xFFC9A96E), fontSize: 12),
              ),
            ],
          ),
        ],
      ),
    );
  }
}
