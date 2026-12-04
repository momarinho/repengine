import 'dart:convert';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:repengine_mobile/core/database/app_database.dart';
import 'package:repengine_mobile/core/theme/app_theme.dart';
import 'package:repengine_mobile/features/workout_execution/domain/exercise_demos.dart';
import 'package:repengine_mobile/features/workout_execution/domain/routine_cycle_info.dart';
import 'package:repengine_mobile/features/workout_execution/domain/routine_model.dart';
import 'package:repengine_mobile/features/workout_execution/presentation/widgets/compact_rest_timer_bar.dart';
import 'package:repengine_mobile/features/workout_execution/presentation/widgets/comparative_set_matrix.dart';
import 'package:repengine_mobile/features/workout_execution/presentation/widgets/exercise_demo_sheet.dart';
import 'package:repengine_mobile/features/workout_execution/presentation/widgets/set_log_card.dart';
import 'package:repengine_mobile/features/workout_execution/presentation/widgets/thumb_zone_pad.dart';

void main() {
  group('Graph Engine v2 Parser & Cycle Tests', () {
    test('ParsedRoutine prioritizes resolvedDaysJson and preserves GraphState', () {
      final routine = Routine(
        id: 77,
        name: 'Home Gym Graph',
        description: 'Graph v2',
        blockCount: 2,
        isPublic: false,
        updatedAt: DateTime.utc(2026, 12, 2),
        blocksJson: '[]',
        resolvedDaysJson: jsonEncode([
          {
            'day_id': 'day_a',
            'day_name': 'Day A - Upper',
            'subtitle': 'Strength + Rings',
            'items': [
              {
                'node_id': 'ex_bench',
                'type': 'exercise',
                'exercise_name': 'Barbell Bench Press',
                'exercise_slug': 'barbell_bench_press',
                'target_load': 92.5,
                'sets': 4,
                'target_reps': '5',
                'rest_seconds': 180,
                'at_equipment_cap': true,
              },
              {
                'node_id': 'ss_1',
                'type': 'superset',
                'exercise_a_name': 'Pull-Up Progression',
                'exercise_a_slug': 'pull_up',
                'exercise_b_name': 'Ring Dip',
                'exercise_b_slug': 'parallel_bar_dips',
                'target_load_a': 10.0,
                'target_load_b': 15.0,
                'sets': 3,
                'reps_a': '6-8',
                'reps_b': '8-10',
                'rest_seconds': 90,
              },
            ],
          },
          {
            'day_id': 'day_b',
            'day_name': 'Day B - Lower',
            'items': [
              {
                'node_id': 'plank_1',
                'type': 'exercise_timed',
                'exercise_name': 'Plank',
                'exercise_slug': 'plank',
                'duration': 60,
                'sets': 3,
              }
            ],
          },
        ]),
        graphStateJson: jsonEncode({
          'current_day_id': 'day_b',
          'cycle_count': 3,
          'week_count': 2,
        }),
      );

      final parsed = ParsedRoutine.fromRoutine(routine);

      expect(parsed.isGraphResolved, isTrue);
      expect(parsed.graphState?.cycleCount, equals(3));
      expect(parsed.graphState?.weekCount, equals(2));
      expect(parsed.sections, hasLength(2));

      final dayA = parsed.sections[0];
      expect(dayA.id, equals('day_a'));
      expect(dayA.exercises, hasLength(2));
      expect(dayA.exercises[0].exerciseSlug, equals('barbell_bench_press'));
      expect(dayA.exercises[0].targetLoad, equals(92.5));
      expect(dayA.exercises[0].atEquipmentCap, isTrue);
      expect(dayA.exercises[0].isGraphResolved, isTrue);

      final superset = dayA.exercises[1];
      expect(superset.isSuperset, isTrue);
      expect(superset.exerciseASlug, equals('pull_up'));
      expect(superset.exerciseBSlug, equals('parallel_bar_dips'));
      expect(superset.formattedTargetLoad, equals('10 / 15 kg'));

      final dayB = parsed.sections[1];
      expect(dayB.exercises.first.durationSeconds, equals(60));
      expect(dayB.exercises.first.exerciseSlug, equals('plank'));

      final cycle = RoutineCycleInfo.calculate(
        sections: parsed.sections,
        completedSessions: const [],
        workflowId: 77,
        graphCurrentDayId: parsed.graphState?.currentDayId,
      );
      expect(cycle.nextSection?.id, equals('day_b'));
    });
  });

  group('Offline RepDB Exercise Demo Tests', () {
    test('resolveExerciseDemo resolves by slug, exact name, and alias', () {
      final bySlug = resolveExerciseDemo(slug: 'pull_up', name: 'Weighted Pull-Up');
      expect(bySlug.hasArt, isTrue);
      expect(bySlug.demo!.images.first.assetPath, startsWith('assets/demos/repdb/'));

      final byAlias = resolveExerciseDemo(name: 'Barbell Bench Press (BBB 5x10)');
      expect(byAlias.slug, equals('barbell_bench_press'));
      expect(byAlias.hasArt, isTrue);

      final custom = resolveExerciseDemo(slug: 'custom', name: 'Sled Drag');
      expect(custom.hasArt, isFalse);
      expect(custom.displayName, equals('Sled Drag'));
    });

    testWidgets('ExerciseDemoSheet renders superset A/B tabs and offline cues', (tester) async {
      const superset = RoutineExercise(
        blockClientId: 'ss_1',
        nodeTypeSlug: 'superset',
        name: 'Pull-Up + Squat',
        exerciseAName: 'Pull-Up',
        exerciseASlug: 'pull_up',
        exerciseBName: 'Barbell Back Squat',
        exerciseBSlug: 'barbell_squat',
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: ExerciseDemoSheet(demos: resolveRoutineExerciseDemos(superset)),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Pull-Up'), findsOneWidget);
      expect(find.text('A: Pull-Up'), findsOneWidget);
      expect(find.text('B: Barbell Back Squat'), findsOneWidget);
      expect(find.text('TARGET MUSCLES'), findsOneWidget);
      expect(find.text('EXECUTION'), findsOneWidget);

      await tester.tap(find.text('B: Barbell Back Squat'));
      await tester.pumpAndSettle();
      expect(find.text('Barbell Back Squat'), findsOneWidget);
    });
  });

  group('Timed Exercise & Superset HUD Simplification Tests', () {
    test('RoutineExercise timed exercises avoid 300 reps bug and format clock', () {
      const timed = RoutineExercise(
        blockClientId: 'blk_warmup',
        nodeTypeSlug: 'exercise_timed',
        name: 'Dynamic Warm-up & Joint Mobility',
        reps: '300s',
        durationSeconds: 300,
      );

      expect(timed.isTimed, isTrue);
      expect(timed.targetRepCount, equals(1));
      expect(timed.formattedTargetDuration, equals('05:00'));
    });

    testWidgets('ThumbZonePad timed mode hides 1RM/Load/Reps and logs duration', (tester) async {
      int? loggedDuration;

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: ThumbZonePad(
              exerciseName: 'Dynamic Warm-up & Joint Mobility',
              showHeader: false,
              isTimed: true,
              initialDurationSeconds: 300,
              onLogTimed: (dur) => loggedDuration = dur,
              onLogSet: (_, _, _) {},
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('TIMED EFFORT'), findsOneWidget);
      expect(find.text('05:00'), findsOneWidget);
      expect(find.text('LOG TIMED SET (05:00)'), findsOneWidget);
      expect(find.textContaining('Consensus 1RM'), findsNothing);
      expect(find.text('LOAD (KG)'), findsNothing);

      await tester.tap(find.text('+30s'));
      await tester.pumpAndSettle();
      expect(find.text('LOG TIMED SET (05:30)'), findsOneWidget);

      await tester.tap(find.text('LOG TIMED SET (05:30)'));
      await tester.pumpAndSettle();
      expect(loggedDuration, equals(330));
    });

    testWidgets('ThumbZonePad superset mode edits independent A and B loads/reps', (tester) async {
      double? loggedA;
      double? loggedB;
      int? repsA;
      int? repsB;

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: ThumbZonePad(
              exerciseName: 'Chin-Up + Squat',
              showHeader: false,
              isSuperset: true,
              exerciseAName: 'Chin-Up',
              exerciseBName: 'Squat',
              initialLoad: 0.0,
              initialLoadB: 30.0,
              initialReps: 5,
              initialRepsB: 8,
              onLogSuperset: (a, b, rA, rB, _) {
                loggedA = a;
                loggedB = b;
                repsA = rA;
                repsB = rB;
              },
              onLogSet: (_, _, _) {},
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Chin-Up'), findsOneWidget);
      expect(find.text('Squat'), findsOneWidget);
      expect(find.text('0 kg'), findsOneWidget);
      expect(find.text('30 kg'), findsOneWidget);
      expect(find.text('LOG SET (0/30 kg × 5/8)'), findsOneWidget);
      expect(find.textContaining('Consensus 1RM'), findsNothing);

      // Increment B load (+2.5 is the second +2.5 button)
      await tester.tap(find.text('+2.5').last);
      await tester.pumpAndSettle();

      await tester.tap(find.text('LOG SET (0/32.5 kg × 5/8)'));
      await tester.pumpAndSettle();

      expect(loggedA, equals(0.0));
      expect(loggedB, equals(32.5));
      expect(repsA, equals(5));
      expect(repsB, equals(8));
    });

    testWidgets('SetLogCard formats timed and superset logs cleanly without 1RM 0.0 noise', (tester) async {
      final timedLog = WorkoutSetLogData(
        id: 1,
        clientId: 'l1',
        sessionClientId: 's1',
        blockClientId: 'b1',
        nodeTypeSlug: 'exercise_timed',
        setIndex: 1,
        actualReps: '300s',
        actualLoad: '0',
        actualRpe: '',
        prescribedReps: '300s',
        prescribedLoad: '0',
        completed: true,
        createdAt: DateTime.now().toUtc(),
      );

      final supersetLog = WorkoutSetLogData(
        id: 2,
        clientId: 'l2',
        sessionClientId: 's1',
        blockClientId: 'b2',
        nodeTypeSlug: 'superset',
        setIndex: 2,
        actualReps: '5 / 8',
        actualLoad: '0 / 32.5 kg',
        actualRpe: '8.0',
        prescribedReps: '5-8 / 5-8',
        prescribedLoad: '0 / 30 kg',
        completed: true,
        createdAt: DateTime.now().toUtc(),
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: Column(
              children: [
                SetLogCard(log: timedLog),
                SetLogCard(log: supersetLog),
              ],
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Duration: 300s'), findsOneWidget);
      expect(find.text('0 / 32.5 kg × 5 / 8 reps'), findsOneWidget);
      expect(find.textContaining('1RM: 0.0'), findsNothing);
    });

    testWidgets('ComparativeSetMatrix displays completed, current, pending, and previous rows', (tester) async {
      final prevLog = WorkoutSetLogData(
        id: 10,
        clientId: 'prev-1',
        sessionClientId: 'sess-prev',
        blockClientId: 'blk_sq',
        nodeTypeSlug: 'exercise',
        setIndex: 1,
        actualReps: '5',
        actualLoad: '80.0',
        actualRpe: '8',
        prescribedReps: '5',
        prescribedLoad: '80.0',
        completed: true,
        createdAt: DateTime.now().toUtc(),
      );
      final doneLog = WorkoutSetLogData(
        id: 11,
        clientId: 'cur-1',
        sessionClientId: 'sess-cur',
        blockClientId: 'blk_sq',
        nodeTypeSlug: 'exercise',
        setIndex: 1,
        actualReps: '5',
        actualLoad: '82.5',
        actualRpe: '8',
        prescribedReps: '5',
        prescribedLoad: '82.5',
        completed: true,
        createdAt: DateTime.now().toUtc(),
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: ComparativeSetMatrix(
              totalSets: 3,
              completedLogs: [doneLog],
              previousLogs: [prevLog],
              targetReps: '5',
              targetLoadLabel: '82.5',
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('5 × 80'), findsOneWidget);
      expect(find.text('5 × 82.5 ✓'), findsOneWidget);
      expect(find.text('Current'), findsOneWidget);
      expect(find.text('3'), findsOneWidget);
    });

    testWidgets('CompactRestTimerBar adjusts seconds (-15s/+15s) and skips cleanly', (tester) async {
      bool dismissed = false;

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: CompactRestTimerBar(
              totalSeconds: 90,
              subtitle: 'Up next: Set 2',
              onFinished: () {},
              onDismissed: () => dismissed = true,
            ),
          ),
        ),
      );
      await tester.pump();

      expect(find.text('01:30'), findsOneWidget);
      expect(find.text('Rest Timer'), findsOneWidget);
      expect(find.text('Up next: Set 2'), findsOneWidget);

      await tester.tap(find.text('+15s'));
      await tester.pump();
      expect(find.text('01:45'), findsOneWidget);

      await tester.tap(find.text('-15s'));
      await tester.pump();
      expect(find.text('01:30'), findsOneWidget);

      await tester.tap(find.byTooltip('Skip Rest'));
      await tester.pump();
      expect(dismissed, isTrue);
    });
  });
}
