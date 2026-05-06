// Flutter feature screen template — Riverpod 2 + go_router + retrofit/dio.
//
// TEMPLATE USAGE:
//   1. Copy to: mobile/lib/features/<feature>/presentation/<feature>_screen.dart
//   2. Replace <Feature> / <feature> placeholders globally
//   3. Add route in lib/core/router.dart
//   4. Add corresponding provider in lib/features/<feature>/application/<feature>_providers.dart
//      (template comments below show the shape)
//   5. Add API client methods in lib/core/api/<feature>_api.dart (retrofit-annotated)
//   6. Add widget test in test/features/<feature>/<feature>_screen_test.dart
//
// Conventions:
//   - All user-facing strings via AppLocalizations.of(context). NEVER hard-code es-AR.
//   - Riverpod-generated providers (use @riverpod annotation, run build_runner)
//   - Dark theme only, brand color AppColors.brand (gold).
//   - Loading/error/data via AsyncValue.when — single canonical pattern.
//   - No setState; ConsumerWidget or ConsumerStatefulWidget always.

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../core/l10n/app_localizations.dart';
import '../../../core/theme/app_colors.dart';
import '../../../core/widgets/app_error_view.dart';
import '../../../core/widgets/app_loading.dart';
import '../application/<feature>_providers.dart';
import '../domain/<feature>.dart';

class <Feature>Screen extends ConsumerWidget {
  const <Feature>Screen({super.key});

  static const routePath = '/<feature>';
  static const routeName = '<feature>';

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(<feature>ListProvider);

    return Scaffold(
      appBar: AppBar(
        title: Text(l10n.<feature>Title),
        backgroundColor: Colors.transparent,
        elevation: 0,
      ),
      body: RefreshIndicator(
        color: AppColors.brand,
        onRefresh: () async => ref.invalidate(<feature>ListProvider),
        child: state.when(
          loading: () => const AppLoading(),
          error: (err, _) => AppErrorView(
            message: err.toString(),
            onRetry: () => ref.invalidate(<feature>ListProvider),
          ),
          data: (items) {
            if (items.isEmpty) {
              return _EmptyState(message: l10n.<feature>Empty);
            }
            return ListView.separated(
              padding: const EdgeInsets.all(16),
              itemCount: items.length,
              separatorBuilder: (_, __) => const SizedBox(height: 12),
              itemBuilder: (context, i) => _<Feature>Card(item: items[i]),
            );
          },
        ),
      ),
    );
  }
}

class _<Feature>Card extends StatelessWidget {
  const _<Feature>Card({required this.item});
  final <Feature> item;

  @override
  Widget build(BuildContext context) {
    return Card(
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: () => context.pushNamed(
          '<feature>Detail',
          pathParameters: {'id': item.id},
        ),
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      item.name,
                      style: Theme.of(context).textTheme.titleMedium,
                    ),
                    const SizedBox(height: 4),
                    if (item.description != null)
                      Text(
                        item.description!,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: Theme.of(context).textTheme.bodySmall,
                      ),
                  ],
                ),
              ),
              const Icon(Icons.chevron_right, color: AppColors.brand),
            ],
          ),
        ),
      ),
    );
  }
}

class _EmptyState extends StatelessWidget {
  const _EmptyState({required this.message});
  final String message;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(32),
        child: Text(
          message,
          textAlign: TextAlign.center,
          style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: Theme.of(context).colorScheme.onSurfaceVariant,
              ),
        ),
      ),
    );
  }
}

// =============================================================================
// COMPANION FILE: lib/features/<feature>/application/<feature>_providers.dart
// =============================================================================
//
// import 'package:riverpod_annotation/riverpod_annotation.dart';
// import '../../../core/api/<feature>_api.dart';
// import '../../../core/api/api_client_provider.dart';
// import '../domain/<feature>.dart';
//
// part '<feature>_providers.g.dart';
//
// @riverpod
// <Feature>Api <feature>Api(<Feature>ApiRef ref) {
//   final dio = ref.watch(apiClientProvider);
//   return <Feature>Api(dio);
// }
//
// @riverpod
// Future<List<<Feature>>> <feature>List(<Feature>ListRef ref) async {
//   final api = ref.watch(<feature>ApiProvider);
//   final res = await api.list();
//   return res.items;
// }

// =============================================================================
// COMPANION FILE: lib/core/api/<feature>_api.dart
// =============================================================================
//
// import 'package:dio/dio.dart';
// import 'package:retrofit/retrofit.dart';
// import '../../features/<feature>/domain/<feature>.dart';
// import 'list_response.dart';
//
// part '<feature>_api.g.dart';
//
// @RestApi()
// abstract class <Feature>Api {
//   factory <Feature>Api(Dio dio, {String baseUrl}) = _<Feature>Api;
//
//   @GET('/v1/<feature>')
//   Future<ListResponse<<Feature>>> list({
//     @Query('cursor') String? cursor,
//     @Query('limit') int limit = 20,
//   });
//
//   @GET('/v1/<feature>/{id}')
//   Future<<Feature>> get(@Path('id') String id);
// }

// =============================================================================
// COMPANION FILE: test/features/<feature>/<feature>_screen_test.dart
// =============================================================================
//
// void main() {
//   testWidgets('renders empty state when list is empty', (tester) async {
//     await tester.pumpWidget(
//       ProviderScope(
//         overrides: [
//           <feature>ListProvider.overrideWith((ref) async => []),
//         ],
//         child: const MaterialApp(home: <Feature>Screen()),
//       ),
//     );
//     await tester.pumpAndSettle();
//     expect(find.text('— empty l10n string —'), findsOneWidget);
//   });
// }
