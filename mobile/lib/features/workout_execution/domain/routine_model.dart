import 'dart:convert';
import 'package:flutter/foundation.dart';
import 'package:repengine_core/repengine_core.dart';
import '../../../../core/database/app_database.dart';

part 'routine_parser.dart';
part 'routine_import.dart';

@immutable
class RoutineExercise {
  final String blockClientId;
  final String nodeTypeSlug;
  final String name;
  final String? exerciseSlug;
  final int sets;
  final String reps;
  final double targetLoad;
  final int restSeconds;
  final String? progressionType;
  final double? progressionIncrement;
  final int? progressionMinReps;
  final int? progressionMaxReps;
  final String? progressionRule;
  final double? equipmentCap;
  final bool atEquipmentCap;
  final List<WarmupSet> warmupSets;
  final int? durationSeconds;
  final double? targetRpe;
  final String? notes;
  final bool isGraphResolved;

  // Superset A & B parameters
  final String? exerciseAName;
  final String? exerciseASlug;
  final String? exerciseBName;
  final String? exerciseBSlug;
  final double? targetLoadA;
  final double? targetLoadB;
  final String? repsA;
  final String? repsB;
  final String? progressionTypeA;
  final double? progressionIncrementA;
  final double? progressionIncrementB;
  final String? progressionTypeB;
  final int? progressionMinRepsA;
  final int? progressionMaxRepsA;
  final int? progressionMinRepsB;
  final int? progressionMaxRepsB;

  const RoutineExercise({
    required this.blockClientId,
    required this.nodeTypeSlug,
    required this.name,
    this.exerciseSlug,
    this.sets = 3,
    this.reps = '5',
    this.targetLoad = 100.0,
    this.restSeconds = 90,
    this.progressionType,
    this.progressionIncrement,
    this.progressionMinReps,
    this.progressionMaxReps,
    this.progressionRule,
    this.equipmentCap,
    this.atEquipmentCap = false,
    this.warmupSets = const [],
    this.durationSeconds,
    this.targetRpe,
    this.notes,
    this.isGraphResolved = false,
    this.exerciseAName,
    this.exerciseASlug,
    this.exerciseBName,
    this.exerciseBSlug,
    this.targetLoadA,
    this.targetLoadB,
    this.repsA,
    this.repsB,
    this.progressionTypeA,
    this.progressionTypeB,
    this.progressionIncrementA,
    this.progressionIncrementB,
    this.progressionMinRepsA,
    this.progressionMaxRepsA,
    this.progressionMinRepsB,
    this.progressionMaxRepsB,
  });

  bool get isSuperset =>
      nodeTypeSlug == 'superset' || (exerciseAName != null && exerciseBName != null);

  bool get isTimed =>
      nodeTypeSlug == 'exercise_timed' ||
      (durationSeconds != null && durationSeconds! > 0);

  String get formattedTargetDuration {
    final sec = durationSeconds ?? 60;
    if (sec >= 60) {
      final mins = (sec ~/ 60).toString().padLeft(2, '0');
      final rem = (sec % 60).toString().padLeft(2, '0');
      return '$mins:$rem';
    }
    return '${sec}s';
  }

  /// Formatted target load string accounting for supersets (e.g. "0 / 35 kg" or "80 kg")
  String get formattedTargetLoad {
    if (isSuperset) {
      final a = targetLoadA ?? (targetLoad > 0 ? targetLoad : 0.0);
      final b = targetLoadB ?? 0.0;
      final strA = a % 1 == 0 ? a.toInt().toString() : a.toStringAsFixed(1);
      final strB = b % 1 == 0 ? b.toInt().toString() : b.toStringAsFixed(1);
      return '$strA / $strB kg';
    }
    final str = targetLoad % 1 == 0 ? targetLoad.toInt().toString() : targetLoad.toStringAsFixed(1);
    return '$str kg';
  }

  /// Resolves the concrete numeric target reps for set logging & progressive overload.
  /// Correctly handles rep ranges (e.g. "6-8" -> 6), double progression minimums, and numeric strings.
  int get targetRepCount {
    if (isTimed) return 1;
    if (progressionMinReps != null && progressionMinReps! > 0) {
      return progressionMinReps!;
    }
    final match = RegExp(r'\d+').firstMatch(reps);
    if (match != null) {
      return int.tryParse(match.group(0)!) ?? 5;
    }
    return 5;
  }

  int get targetRepCountB {
    if (progressionMinRepsB != null && progressionMinRepsB! > 0) {
      return progressionMinRepsB!;
    }
    if (repsB != null) {
      final match = RegExp(r'\d+').firstMatch(repsB!);
      if (match != null) {
        return int.tryParse(match.group(0)!) ?? 5;
      }
    }
    return targetRepCount;
  }
}

@immutable
class RoutineSection {
  final String id;
  final String title;
  final String subtitle;
  final List<RoutineExercise> exercises;

  const RoutineSection({
    required this.id,
    required this.title,
    this.subtitle = '',
    this.exercises = const [],
  });
}

@immutable
class ParsedRoutine {
  final int id;
  final String name;
  final String description;
  final List<RoutineSection> sections;
  final GraphState? graphState;
  final bool isGraphResolved;

  const ParsedRoutine({
    required this.id,
    required this.name,
    this.description = '',
    this.sections = const [],
    this.graphState,
    this.isGraphResolved = false,
  });

  static ParsedRoutine fromRoutine(Routine routine) =>
      _parseRoutineFromRecord(routine);

  /// Default built-in GZCLP hybrid routine when no routines have been synced yet
  static ParsedRoutine defaultGzclp() {
    return fromRoutine(Routine(
      id: 2,
      name: 'GZCLP Hybrid 4-Day',
      description: 'Classic Tier 1/2/3 progression protocol',
      blockCount: 10,
      isPublic: true,
      updatedAt: DateTime.now().toUtc(),
      blocksJson: '[]',
      resolvedDaysJson: '[]',
      graphStateJson: '{}',
    ));
  }
}

List<RoutineSection> _defaultGzclpSections() => [
          RoutineSection(
            id: 'sec_day1',
            title: 'Workout A (GZCLP Hybrid)',
            subtitle: 'Squat T1 & Bench Press T2',
            exercises: [
              const RoutineExercise(
                blockClientId: 'blk_squat',
                nodeTypeSlug: 'exercise_squat',
                name: 'Barbell Back Squat',
                sets: 5,
                reps: '5',
                targetLoad: 100.0,
                restSeconds: 180,
              ),
              const RoutineExercise(
                blockClientId: 'blk_bench_t2',
                nodeTypeSlug: 'exercise_bench',
                name: 'Bench Press (T2 Volume)',
                sets: 3,
                reps: '10',
                targetLoad: 70.0,
                restSeconds: 120,
              ),
              const RoutineExercise(
                blockClientId: 'blk_lat_pulldown',
                nodeTypeSlug: 'exercise_lat_pulldown',
                name: 'Lat Pulldown (T3 Accessory)',
                sets: 3,
                reps: '15',
                targetLoad: 45.0,
                restSeconds: 90,
              ),
            ],
          ),
          RoutineSection(
            id: 'sec_day2',
            title: 'Workout B (Deadlift & OHP)',
            subtitle: 'Overhead Press T1 & Deadlift T2',
            exercises: [
              const RoutineExercise(
                blockClientId: 'blk_ohp',
                nodeTypeSlug: 'exercise_ohp',
                name: 'Overhead Press (OHP)',
                sets: 5,
                reps: '3',
                targetLoad: 50.0,
                restSeconds: 180,
              ),
              const RoutineExercise(
                blockClientId: 'blk_deadlift_t2',
                nodeTypeSlug: 'exercise_deadlift',
                name: 'Deadlift (T2 Volume)',
                sets: 3,
                reps: '10',
                targetLoad: 110.0,
                restSeconds: 120,
              ),
              const RoutineExercise(
                blockClientId: 'blk_db_row',
                nodeTypeSlug: 'exercise_db_row',
                name: 'Dumbbell Row (T3 Accessory)',
                sets: 3,
                reps: '15',
                targetLoad: 24.0,
                restSeconds: 90,
              ),
            ],
          ),
          RoutineSection(
            id: 'sec_day3',
            title: 'Workout C (Bench & Squat)',
            subtitle: 'Bench Press T1 & Squat T2',
            exercises: [
              const RoutineExercise(
                blockClientId: 'blk_bench_t1',
                nodeTypeSlug: 'exercise_bench',
                name: 'Bench Press (T1 Heavy)',
                sets: 5,
                reps: '3',
                targetLoad: 85.0,
                restSeconds: 180,
              ),
              const RoutineExercise(
                blockClientId: 'blk_squat_t2',
                nodeTypeSlug: 'exercise_squat',
                name: 'Barbell Back Squat (T2 Volume)',
                sets: 3,
                reps: '10',
                targetLoad: 80.0,
                restSeconds: 120,
              ),
            ],
          ),
          RoutineSection(
            id: 'sec_day4',
            title: 'Workout D (Deadlift & OHP)',
            subtitle: 'Deadlift T1 & Overhead Press T2',
            exercises: [
              const RoutineExercise(
                blockClientId: 'blk_deadlift_t1',
                nodeTypeSlug: 'exercise_deadlift',
                name: 'Deadlift (T1 Heavy)',
                sets: 5,
                reps: '3',
                targetLoad: 140.0,
                restSeconds: 180,
              ),
              const RoutineExercise(
                blockClientId: 'blk_ohp_t2',
                nodeTypeSlug: 'exercise_ohp',
                name: 'Overhead Press (T2 Volume)',
                sets: 3,
                reps: '10',
                targetLoad: 40.0,
                restSeconds: 120,
              ),
            ],
          ),
];
