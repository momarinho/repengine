import 'dart:convert';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:repengine_mobile/core/database/app_database.dart';
import 'package:repengine_mobile/core/theme/app_theme.dart';
import 'package:repengine_mobile/features/workout_execution/domain/exercise_demos.dart';
import 'package:repengine_mobile/features/workout_execution/domain/routine_cycle_info.dart';
import 'package:repengine_mobile/features/workout_execution/domain/routine_model.dart';
import 'package:repengine_mobile/features/workout_execution/presentation/widgets/exercise_demo_sheet.dart';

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
}
