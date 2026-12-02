import 'package:meta/meta.dart';

double? _toDouble(dynamic value) {
  if (value == null) return null;
  if (value is num) return value.toDouble();
  return double.tryParse(value.toString());
}

int? _toInt(dynamic value) {
  if (value == null) return null;
  if (value is int) return value;
  if (value is num) return value.toInt();
  return int.tryParse(value.toString());
}

@immutable
class WarmupSet {
  final int setNumber;
  final double percentage;
  final double load;
  final int reps;

  const WarmupSet({
    required this.setNumber,
    required this.percentage,
    required this.load,
    required this.reps,
  });

  Map<String, dynamic> toJson() => {
    'set_number': setNumber,
    'percentage': percentage,
    'load': load,
    'reps': reps,
  };

  factory WarmupSet.fromJson(Map<String, dynamic> json) => WarmupSet(
    setNumber: _toInt(json['set_number']) ?? 1,
    percentage: _toDouble(json['percentage']) ?? 0.0,
    load: _toDouble(json['load']) ?? 0.0,
    reps: _toInt(json['reps']) ?? 0,
  );
}

@immutable
class ResolvedWorkoutItem {
  final String nodeId;
  final String type; // "exercise", "superset", "exercise_timed", "rest"
  final String? exerciseName;
  final String? exerciseSlug;
  final double? targetLoad;
  final String? loadUnit;
  final int? sets;
  final String? targetReps;
  final int? minReps;
  final int? maxReps;
  final double? targetRpe;
  final int? restSeconds;
  final String? notes;
  final double? equipmentCap;
  final bool atEquipmentCap;
  final List<WarmupSet> warmupSets;
  final int? duration;

  // Superset fields
  final String? exerciseAName;
  final String? exerciseASlug;
  final String? exerciseBName;
  final String? exerciseBSlug;
  final double? targetLoadA;
  final double? targetLoadB;
  final String? loadUnitA;
  final String? loadUnitB;
  final String? repsA;
  final String? repsB;
  final int? minRepsA;
  final int? maxRepsA;
  final int? minRepsB;
  final int? maxRepsB;
  final double? equipmentCapA;
  final double? equipmentCapB;
  final bool atEquipmentCapA;
  final bool atEquipmentCapB;

  const ResolvedWorkoutItem({
    required this.nodeId,
    required this.type,
    this.exerciseName,
    this.exerciseSlug,
    this.targetLoad,
    this.loadUnit,
    this.sets,
    this.targetReps,
    this.minReps,
    this.maxReps,
    this.targetRpe,
    this.restSeconds,
    this.notes,
    this.equipmentCap,
    this.atEquipmentCap = false,
    this.warmupSets = const [],
    this.duration,
    this.exerciseAName,
    this.exerciseASlug,
    this.exerciseBName,
    this.exerciseBSlug,
    this.targetLoadA,
    this.targetLoadB,
    this.loadUnitA,
    this.loadUnitB,
    this.repsA,
    this.repsB,
    this.minRepsA,
    this.maxRepsA,
    this.minRepsB,
    this.maxRepsB,
    this.equipmentCapA,
    this.equipmentCapB,
    this.atEquipmentCapA = false,
    this.atEquipmentCapB = false,
  });

  Map<String, dynamic> toJson() => {
    'node_id': nodeId,
    'type': type,
    if (exerciseName != null) 'exercise_name': exerciseName,
    if (exerciseSlug != null) 'exercise_slug': exerciseSlug,
    if (targetLoad != null) 'target_load': targetLoad,
    if (loadUnit != null) 'load_unit': loadUnit,
    if (sets != null) 'sets': sets,
    if (targetReps != null) 'target_reps': targetReps,
    if (minReps != null) 'min_reps': minReps,
    if (maxReps != null) 'max_reps': maxReps,
    if (targetRpe != null) 'target_rpe': targetRpe,
    if (restSeconds != null) 'rest_seconds': restSeconds,
    if (notes != null) 'notes': notes,
    if (equipmentCap != null) 'equipment_cap': equipmentCap,
    if (atEquipmentCap) 'at_equipment_cap': atEquipmentCap,
    if (warmupSets.isNotEmpty)
      'warmup_sets': warmupSets.map((w) => w.toJson()).toList(),
    if (duration != null) 'duration': duration,
    if (exerciseAName != null) 'exercise_a_name': exerciseAName,
    if (exerciseASlug != null) 'exercise_a_slug': exerciseASlug,
    if (exerciseBName != null) 'exercise_b_name': exerciseBName,
    if (exerciseBSlug != null) 'exercise_b_slug': exerciseBSlug,
    if (targetLoadA != null) 'target_load_a': targetLoadA,
    if (targetLoadB != null) 'target_load_b': targetLoadB,
    if (loadUnitA != null) 'load_unit_a': loadUnitA,
    if (loadUnitB != null) 'load_unit_b': loadUnitB,
    if (repsA != null) 'reps_a': repsA,
    if (repsB != null) 'reps_b': repsB,
    if (minRepsA != null) 'min_reps_a': minRepsA,
    if (maxRepsA != null) 'max_reps_a': maxRepsA,
    if (minRepsB != null) 'min_reps_b': minRepsB,
    if (maxRepsB != null) 'max_reps_b': maxRepsB,
    if (equipmentCapA != null) 'equipment_cap_a': equipmentCapA,
    if (equipmentCapB != null) 'equipment_cap_b': equipmentCapB,
    if (atEquipmentCapA) 'at_equipment_cap_a': atEquipmentCapA,
    if (atEquipmentCapB) 'at_equipment_cap_b': atEquipmentCapB,
  };

  factory ResolvedWorkoutItem.fromJson(Map<String, dynamic> json) {
    return ResolvedWorkoutItem(
      nodeId: json['node_id']?.toString() ?? '',
      type: json['type']?.toString() ?? 'exercise',
      exerciseName: json['exercise_name']?.toString(),
      exerciseSlug: json['exercise_slug']?.toString(),
      targetLoad: _toDouble(json['target_load']),
      loadUnit: json['load_unit']?.toString(),
      sets: _toInt(json['sets']),
      targetReps: json['target_reps']?.toString(),
      minReps: _toInt(json['min_reps']),
      maxReps: _toInt(json['max_reps']),
      targetRpe: _toDouble(json['target_rpe']),
      restSeconds: _toInt(json['rest_seconds']),
      notes: json['notes']?.toString(),
      equipmentCap: _toDouble(json['equipment_cap']),
      atEquipmentCap: json['at_equipment_cap'] as bool? ?? false,
      warmupSets: (json['warmup_sets'] as List<dynamic>?)
              ?.whereType<Map<String, dynamic>>()
              .map(WarmupSet.fromJson)
              .toList() ??
          const [],
      duration: _toInt(json['duration']),
      exerciseAName: json['exercise_a_name']?.toString(),
      exerciseASlug: json['exercise_a_slug']?.toString(),
      exerciseBName: json['exercise_b_name']?.toString(),
      exerciseBSlug: json['exercise_b_slug']?.toString(),
      targetLoadA: _toDouble(json['target_load_a']),
      targetLoadB: _toDouble(json['target_load_b']),
      loadUnitA: json['load_unit_a']?.toString(),
      loadUnitB: json['load_unit_b']?.toString(),
      repsA: json['reps_a']?.toString(),
      repsB: json['reps_b']?.toString(),
      minRepsA: _toInt(json['min_reps_a']),
      maxRepsA: _toInt(json['max_reps_a']),
      minRepsB: _toInt(json['min_reps_b']),
      maxRepsB: _toInt(json['max_reps_b']),
      equipmentCapA: _toDouble(json['equipment_cap_a']),
      equipmentCapB: _toDouble(json['equipment_cap_b']),
      atEquipmentCapA: json['at_equipment_cap_a'] as bool? ?? false,
      atEquipmentCapB: json['at_equipment_cap_b'] as bool? ?? false,
    );
  }
}

@immutable
class ResolvedWorkoutDay {
  final String dayId;
  final String dayName;
  final String subtitle;
  final int estimatedMinutes;
  final List<ResolvedWorkoutItem> items;

  const ResolvedWorkoutDay({
    required this.dayId,
    required this.dayName,
    this.subtitle = '',
    this.estimatedMinutes = 0,
    this.items = const [],
  });

  Map<String, dynamic> toJson() => {
    'day_id': dayId,
    'day_name': dayName,
    if (subtitle.isNotEmpty) 'subtitle': subtitle,
    if (estimatedMinutes > 0) 'estimated_minutes': estimatedMinutes,
    'items': items.map((i) => i.toJson()).toList(),
  };

  factory ResolvedWorkoutDay.fromJson(Map<String, dynamic> json) {
    return ResolvedWorkoutDay(
      dayId: json['day_id']?.toString() ?? '',
      dayName: json['day_name']?.toString() ?? '',
      subtitle: json['subtitle']?.toString() ?? '',
      estimatedMinutes: _toInt(json['estimated_minutes']) ?? 0,
      items: (json['items'] as List<dynamic>?)
              ?.whereType<Map<String, dynamic>>()
              .map(ResolvedWorkoutItem.fromJson)
              .toList() ??
          const [],
    );
  }
}

@immutable
class GraphExerciseState {
  final String? stage;
  final double load;
  final double? maxLoad;
  final String? reps;
  final int? minReps;
  final int? maxReps;
  final int? sets;
  final int consecutiveSuccesses;
  final int consecutiveFailures;
  final bool atEquipmentCap;

  const GraphExerciseState({
    this.stage,
    required this.load,
    this.maxLoad,
    this.reps,
    this.minReps,
    this.maxReps,
    this.sets,
    this.consecutiveSuccesses = 0,
    this.consecutiveFailures = 0,
    this.atEquipmentCap = false,
  });

  Map<String, dynamic> toJson() => {
    if (stage != null) 'stage': stage,
    'load': load,
    if (maxLoad != null) 'max_load': maxLoad,
    if (reps != null) 'reps': reps,
    if (minReps != null) 'min_reps': minReps,
    if (maxReps != null) 'max_reps': maxReps,
    if (sets != null) 'sets': sets,
    'consecutive_successes': consecutiveSuccesses,
    'consecutive_failures': consecutiveFailures,
    'at_equipment_cap': atEquipmentCap,
  };

  factory GraphExerciseState.fromJson(Map<String, dynamic> json) {
    return GraphExerciseState(
      stage: json['stage']?.toString(),
      load: _toDouble(json['load']) ?? 0.0,
      maxLoad: _toDouble(json['max_load']),
      reps: json['reps']?.toString(),
      minReps: _toInt(json['min_reps']),
      maxReps: _toInt(json['max_reps']),
      sets: _toInt(json['sets']),
      consecutiveSuccesses: _toInt(json['consecutive_successes']) ?? 0,
      consecutiveFailures: _toInt(json['consecutive_failures']) ?? 0,
      atEquipmentCap: json['at_equipment_cap'] as bool? ?? false,
    );
  }
}

@immutable
class GraphState {
  final String currentDayId;
  final int cycleCount;
  final int weekCount;
  final Map<String, double> trainingMaxes;
  final Map<String, GraphExerciseState> exerciseStates;

  const GraphState({
    this.currentDayId = '',
    this.cycleCount = 1,
    this.weekCount = 1,
    this.trainingMaxes = const {},
    this.exerciseStates = const {},
  });

  Map<String, dynamic> toJson() => {
    'current_day_id': currentDayId,
    'cycle_count': cycleCount,
    'week_count': weekCount,
    'training_maxes': trainingMaxes,
    'exercise_states': exerciseStates.map((k, v) => MapEntry(k, v.toJson())),
  };

  factory GraphState.fromJson(Map<String, dynamic> json) {
    final rawTms = json['training_maxes'] as Map<String, dynamic>? ?? const {};
    final tms = <String, double>{};
    for (final e in rawTms.entries) {
      final v = _toDouble(e.value);
      if (v != null) tms[e.key] = v;
    }

    final rawEx = json['exercise_states'] as Map<String, dynamic>? ?? const {};
    final exStates = <String, GraphExerciseState>{};
    for (final e in rawEx.entries) {
      if (e.value is Map<String, dynamic>) {
        exStates[e.key] = GraphExerciseState.fromJson(
          e.value as Map<String, dynamic>,
        );
      }
    }

    return GraphState(
      currentDayId: json['current_day_id']?.toString() ?? '',
      cycleCount: _toInt(json['cycle_count']) ?? 1,
      weekCount: _toInt(json['week_count']) ?? 1,
      trainingMaxes: tms,
      exerciseStates: exStates,
    );
  }
}
