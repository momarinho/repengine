import 'package:drift/drift.dart';
import 'package:drift/native.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:repengine_mobile/core/database/app_database.dart';
import 'package:repengine_mobile/core/database/database_provider.dart';
import 'package:repengine_mobile/core/network/server_config.dart';
import 'package:repengine_mobile/core/theme/app_theme.dart';
import 'package:repengine_mobile/features/workout_execution/presentation/workout_execution_screen.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  setUp(() {
    driftRuntimeOptions.dontWarnAboutMultipleDatabases = true;
    SharedPreferences.setMockInitialValues({});
  });

  testWidgets('WorkoutExecutionScreen starts session and logs set with live UI update', (
    WidgetTester tester,
  ) async {
    final db = AppDatabase.forTesting(NativeDatabase.memory());

    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          appDatabaseProvider.overrideWithValue(db),
          serverHealthProvider.overrideWith((ref) => ServerHealthNotifier(ref, autoStartTimer: false)),
        ],
        child: MaterialApp(
          theme: AppTheme.darkTheme,
          home: const WorkoutExecutionScreen(),
        ),
      ),
    );
    await tester.pumpAndSettle();

    // 1. Initial Home dashboard + 3-tab navigation (Workout, History, Settings)
    expect(find.text("TODAY'S WORKOUT"), findsOneWidget);
    expect(find.text('Start Workout'), findsOneWidget);

    await tester.tap(find.text('Settings'));
    await tester.pumpAndSettle();
    expect(find.text('RepEngine Web Account'), findsOneWidget);
    expect(find.text('API Endpoint (VPS / LAN)'), findsOneWidget);

    await tester.tap(find.text('Workout'));
    await tester.pumpAndSettle();

    // 2. Start workout
    await tester.tap(find.text('Start Workout'));
    await tester.pumpAndSettle();

    // 3. Verify active Player appeared with Comparative Set Matrix
    expect(find.text('SET 1 OF 5'), findsOneWidget);
    expect(find.text('Barbell Back Squat'), findsOneWidget);
    expect(find.text('Current'), findsOneWidget);

    // 4. Complete a set
    expect(find.text('LOG SET 1'), findsOneWidget);
    await tester.tap(find.text('LOG SET 1'));
    await tester.pumpAndSettle();

    // 5. Verify set logged inside matrix and floating rest timer opened
    expect(find.text('5 × 100 ✓'), findsOneWidget);
    expect(find.text('Rest Timer'), findsOneWidget);

    // Skip rest timer to cancel periodic ticker
    await tester.tap(find.byTooltip('Skip Rest'));
    await tester.pumpAndSettle();

    // 6. Click Finish and verify WorkoutSummaryDialog opens
    await tester.tap(find.text('Finish'));
    await tester.pumpAndSettle();

    expect(find.text('Finish Workout?'), findsOneWidget);
    expect(find.text('TOTAL VOLUME'), findsOneWidget);
    expect(find.text('SETS / REPS'), findsOneWidget);
    expect(find.text('500 kg'), findsOneWidget); // 100kg x 5 = 500kg

    // Confirm completion
    await tester.tap(find.text('Complete'));
    await tester.pumpAndSettle();

    // 7. Return to Home state
    expect(find.text("TODAY'S WORKOUT"), findsOneWidget);

    await db.close();
  });

  testWidgets('WorkoutExecutionScreen abandons session via top bar Abandon button and confirmation dialog', (
    WidgetTester tester,
  ) async {
    final db = AppDatabase.forTesting(NativeDatabase.memory());

    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          appDatabaseProvider.overrideWithValue(db),
          serverHealthProvider.overrideWith((ref) => ServerHealthNotifier(ref, autoStartTimer: false)),
        ],
        child: MaterialApp(
          theme: AppTheme.darkTheme,
          home: const WorkoutExecutionScreen(),
        ),
      ),
    );
    await tester.pumpAndSettle();

    // 1. Start workout
    await tester.tap(find.text('Start Workout'));
    await tester.pumpAndSettle();

    expect(find.text('SET 1 OF 5'), findsOneWidget);
    expect(find.byTooltip('Abandon Workout'), findsOneWidget);

    // 2. Log a set
    await tester.tap(find.text('LOG SET 1'));
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('Skip Rest'));
    await tester.pumpAndSettle();

    // Verify outbox has 2 items (session + set log)
    var queue = await db.select(db.syncQueueTable).get();
    expect(queue, hasLength(2));

    // 3. Tap Abandon button in top bar
    await tester.tap(find.byTooltip('Abandon Workout'));
    await tester.pumpAndSettle();

    // Verify AbandonWorkoutDialog is displayed
    expect(find.text('Abandon Workout?'), findsOneWidget);
    expect(find.text('Keep Training'), findsOneWidget);

    // 4. Tap Keep Training -> dialog dismisses, session stays active
    await tester.tap(find.text('Keep Training'));
    await tester.pumpAndSettle();

    expect(find.text('SET 2 OF 5'), findsOneWidget);

    // 5. Tap Abandon again and confirm abandonment
    await tester.tap(find.byTooltip('Abandon Workout'));
    await tester.pumpAndSettle();

    // Tap Abandon button inside the confirmation dialog
    await tester.tap(find.widgetWithText(ElevatedButton, 'Abandon'));
    await tester.pumpAndSettle();

    // 6. UI returns to Home state
    expect(find.text("TODAY'S WORKOUT"), findsOneWidget);

    // 7. Verify all traces purged from SQLite
    final sessions = await db.select(db.workoutSessionsTable).get();
    expect(sessions, isEmpty);

    final logs = await db.select(db.workoutSetLogsTable).get();
    expect(logs, isEmpty);

    queue = await db.select(db.syncQueueTable).get();
    expect(queue, isEmpty);

    await db.close();
  });

  testWidgets('WorkoutExecutionScreen abandons session via Discard Workout in WorkoutSummaryDialog', (
    WidgetTester tester,
  ) async {
    final db = AppDatabase.forTesting(NativeDatabase.memory());

    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          appDatabaseProvider.overrideWithValue(db),
          serverHealthProvider.overrideWith((ref) => ServerHealthNotifier(ref, autoStartTimer: false)),
        ],
        child: MaterialApp(
          theme: AppTheme.darkTheme,
          home: const WorkoutExecutionScreen(),
        ),
      ),
    );
    await tester.pumpAndSettle();

    // 1. Start workout
    await tester.tap(find.text('Start Workout'));
    await tester.pumpAndSettle();

    // 2. Open finish summary dialog
    await tester.tap(find.text('Finish'));
    await tester.pumpAndSettle();

    expect(find.text('Finish Workout?'), findsOneWidget);
    expect(find.text('Discard Workout'), findsOneWidget);

    // 3. Tap Discard Workout
    await tester.tap(find.text('Discard Workout'));
    await tester.pumpAndSettle();

    // 4. UI returns to Home state and database is clean
    expect(find.text("TODAY'S WORKOUT"), findsOneWidget);

    final sessions = await db.select(db.workoutSessionsTable).get();
    expect(sessions, isEmpty);

    final queue = await db.select(db.syncQueueTable).get();
    expect(queue, isEmpty);

    await db.close();
  });
}
