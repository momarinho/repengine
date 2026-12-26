part of 'routine_model.dart';

ParsedRoutine _parseRoutineFromRecord(Routine routine) {
    GraphState? parsedGraphState;
    try {
      if (routine.graphStateJson.isNotEmpty && routine.graphStateJson != '{}') {
        final decodedState = jsonDecode(routine.graphStateJson);
        if (decodedState is Map<String, dynamic>) {
          parsedGraphState = GraphState.fromJson(decodedState);
        }
      }
    } catch (_) {}

    // 1. Prefer Graph Engine v2 resolved days when synced from Go Core
    try {
      if (routine.resolvedDaysJson.isNotEmpty &&
          routine.resolvedDaysJson != '[]') {
        final decodedDays = jsonDecode(routine.resolvedDaysJson);
        if (decodedDays is List<dynamic> && decodedDays.isNotEmpty) {
          final resolvedDays = decodedDays
              .whereType<Map<String, dynamic>>()
              .map(ResolvedWorkoutDay.fromJson)
              .toList();

          final graphSections = resolvedDays
              .map((day) => _sectionFromResolvedDay(day))
              .where((sec) => sec.exercises.isNotEmpty || resolvedDays.length == 1)
              .toList();

          if (graphSections.isNotEmpty) {
            return ParsedRoutine(
              id: routine.id,
              name: routine.name,
              description: routine.description,
              sections: graphSections,
              graphState: parsedGraphState,
              isGraphResolved: true,
            );
          }
        }
      }
    } catch (_) {}

    List<dynamic> blockList = [];

    try {
      if (routine.blocksJson.isNotEmpty && routine.blocksJson != '[]') {
        blockList = jsonDecode(routine.blocksJson) as List<dynamic>;
      }
    } catch (_) {
      blockList = [];
    }

    if (blockList.isEmpty) {
      // Default GZCLP 4-Day Powerbuilding structure if routine has no custom blocks
      return ParsedRoutine(
        id: routine.id,
        name: routine.name.isNotEmpty ? routine.name : 'GZCLP Hybrid',
        description: routine.description.isNotEmpty
            ? routine.description
            : '4-day powerbuilding linear progression protocol',
        graphState: parsedGraphState,
        sections: _defaultGzclpSections(),
      );
    }

    // Parse block list from Go Core / Web JSON
    RoutineSection? currentSection;
    final parsedSections = <RoutineSection>[];
    var currentExercises = <RoutineExercise>[];

    for (var i = 0; i < blockList.length; i++) {
      final block = blockList[i] as Map<String, dynamic>;
      final slug = block['node_type_slug']?.toString() ?? '';
      final blockId = block['id']?.toString() ?? 'blk_$i';
      final data = (block['data'] as Map<String, dynamic>?) ?? {};

      if (slug == 'section') {
        if (currentSection != null) {
          parsedSections.add(RoutineSection(
            id: currentSection.id,
            title: currentSection.title,
            subtitle: currentSection.subtitle,
            exercises: List.unmodifiable(currentExercises),
          ));
          currentExercises = [];
        }

        final title = data['title']?.toString() ??
            data['label']?.toString() ??
            'Section ${parsedSections.length + 1}';
        final subtitle = data['subtitle']?.toString() ?? '';
        final nodeId = data['node_id']?.toString().trim();
        final sectionId =
            (nodeId != null && nodeId.isNotEmpty) ? nodeId : blockId;

        currentSection = RoutineSection(
          id: sectionId,
          title: title,
          subtitle: subtitle,
        );
      } else if (slug == 'rest') {
        // Standalone rest block: updates rest time of previous exercise if available
        if (currentExercises.isNotEmpty) {
          final restSec = int.tryParse(
                data['duration']?.toString() ??
                    data['rest_seconds']?.toString() ??
                    '',
              ) ??
              90;
          final last = currentExercises.removeLast();
          currentExercises.add(RoutineExercise(
            blockClientId: last.blockClientId,
            nodeTypeSlug: last.nodeTypeSlug,
            name: last.name,
            sets: last.sets,
            reps: last.reps,
            targetLoad: last.targetLoad,
            restSeconds: restSec,
          ));
        }
      } else {
        // Exercise / linear_progression / superset / timed / repeat block
        final isSupersetBlock = slug == 'superset' ||
            (data['exercise_a_name'] != null && data['exercise_b_name'] != null);

        String exerciseName;
        String? exAName;
        String? exBName;
        double? loadA;
        double? loadB;
        String? repsA;
        String? repsB;
        String? progTypeA;
        String? progTypeB;
        double? incA;
        double? incB;
        int? minRepsA;
        int? maxRepsA;
        int? minRepsB;
        int? maxRepsB;

        if (isSupersetBlock) {
          exAName = data['exercise_a_name']?.toString().trim();
          exBName = data['exercise_b_name']?.toString().trim();
          exerciseName = '${exAName ?? "Exercise A"} + ${exBName ?? "Exercise B"}';

          repsA = data['reps_a']?.toString() ?? data['reps']?.toString();
          repsB = data['reps_b']?.toString() ?? data['reps']?.toString();

          loadA = double.tryParse(
            data['start_load_a']?.toString() ??
                data['load_value_a']?.toString() ??
                data['load_a']?.toString() ??
                '',
          );
          loadB = double.tryParse(
            data['start_load_b']?.toString() ??
                data['load_value_b']?.toString() ??
                data['load_b']?.toString() ??
                '',
          );

          progTypeA = data['progression_type_a']?.toString();
          progTypeB = data['progression_type_b']?.toString();
          incA = double.tryParse(data['increment_a']?.toString() ?? '');
          incB = double.tryParse(data['increment_b']?.toString() ?? '');
          minRepsA = int.tryParse(data['min_reps_a']?.toString() ?? '');
          maxRepsA = int.tryParse(data['max_reps_a']?.toString() ?? '');
          minRepsB = int.tryParse(data['min_reps_b']?.toString() ?? '');
          maxRepsB = int.tryParse(data['max_reps_b']?.toString() ?? '');

          if (repsA != null && (minRepsA == null || maxRepsA == null)) {
            final matchA = RegExp(r'(\d+)\s*[-–]\s*(\d+)').firstMatch(repsA);
            if (matchA != null) {
              minRepsA ??= int.tryParse(matchA.group(1)!);
              maxRepsA ??= int.tryParse(matchA.group(2)!);
              progTypeA ??= 'double';
            }
          }

          if (repsB != null && (minRepsB == null || maxRepsB == null)) {
            final matchB = RegExp(r'(\d+)\s*[-–]\s*(\d+)').firstMatch(repsB);
            if (matchB != null) {
              minRepsB ??= int.tryParse(matchB.group(1)!);
              maxRepsB ??= int.tryParse(matchB.group(2)!);
              progTypeB ??= 'double';
            }
          }
        } else if (data['exercise_name'] != null &&
            data['exercise_name'].toString().trim().isNotEmpty) {
          exerciseName = data['exercise_name'].toString().trim();
        } else if (data['title'] != null &&
            data['title'].toString().trim().isNotEmpty) {
          exerciseName = data['title'].toString().trim();
        } else {
          exerciseName = 'Exercise ${currentExercises.length + 1}';
        }

        final sets = int.tryParse(data['sets']?.toString() ?? '') ?? 3;
        final reps = isSupersetBlock && repsA != null && repsB != null
            ? '$repsA / $repsB'
            : (data['reps']?.toString() ??
                (data['reps_a'] != null && data['reps_b'] != null
                    ? '${data['reps_a']} / ${data['reps_b']}'
                    : (data['duration'] != null ? '${data['duration']}s' : '5')));

        final parsedLoad = isSupersetBlock
            ? (loadA ?? 0.0)
            : double.tryParse(
                data['load']?.toString() ??
                    data['load_value']?.toString() ??
                    data['start_load']?.toString() ??
                    data['start_load_a']?.toString() ??
                    '',
              );
        final isBodyweightOrCardio = slug.contains('timed') ||
            slug.contains('repeat') ||
            exerciseName.toLowerCase().contains('jump rope') ||
            exerciseName.toLowerCase().contains('plank') ||
            exerciseName.toLowerCase().contains('pull-up') ||
            exerciseName.toLowerCase().contains('push-up');

        final load = parsedLoad ?? (isBodyweightOrCardio ? 0.0 : 100.0);

        final rest = int.tryParse(data['rest_seconds']?.toString() ??
                data['rest']?.toString() ??
                data['duration']?.toString() ??
                '') ??
            90;

        final prog = data['progression'] as Map<String, dynamic>?;
        final progType = prog?['type']?.toString() ??
            (slug == 'linear_progression' || data['increment'] != null ? 'linear' : null);
        final progIncrement = double.tryParse(
            prog?['increment']?.toString() ?? data['increment']?.toString() ?? '');
        var minReps = int.tryParse(prog?['min_reps']?.toString() ?? '');
        var maxReps = int.tryParse(prog?['max_reps']?.toString() ?? '');
        final progRule = prog?['rule']?.toString() ??
            prog?['progression_rule']?.toString() ??
            data['progression_rule']?.toString();

        if (progType == 'double' || (minReps == null && reps.contains('-'))) {
          final rangeMatch = RegExp(r'(\d+)\s*[-–]\s*(\d+)').firstMatch(reps);
          if (rangeMatch != null) {
            minReps ??= int.tryParse(rangeMatch.group(1)!);
            maxReps ??= int.tryParse(rangeMatch.group(2)!);
          }
        }

        final exSlug = data['exercise_slug']?.toString().trim();
        final exASlug = data['exercise_a_slug']?.toString().trim();
        final exBSlug = data['exercise_b_slug']?.toString().trim();
        final durationSec = int.tryParse(data['duration']?.toString() ?? '');
        final eqCap = double.tryParse(
            data['max_load']?.toString() ?? data['equipment_cap']?.toString() ?? '');

        currentExercises.add(RoutineExercise(
          blockClientId: blockId,
          nodeTypeSlug: slug.isNotEmpty ? slug : (isSupersetBlock ? 'superset' : 'exercise'),
          name: exerciseName,
          exerciseSlug: (exSlug != null && exSlug.isNotEmpty) ? exSlug : null,
          sets: sets,
          reps: reps,
          targetLoad: load,
          restSeconds: rest,
          progressionType: progType,
          progressionIncrement: progIncrement,
          progressionMinReps: minReps,
          progressionMaxReps: maxReps,
          progressionRule: progRule,
          equipmentCap: eqCap,
          durationSeconds: durationSec,
          exerciseAName: exAName,
          exerciseASlug: (exASlug != null && exASlug.isNotEmpty) ? exASlug : null,
          exerciseBName: exBName,
          exerciseBSlug: (exBSlug != null && exBSlug.isNotEmpty) ? exBSlug : null,
          targetLoadA: loadA,
          targetLoadB: loadB,
          repsA: repsA,
          repsB: repsB,
          progressionTypeA: progTypeA,
          progressionTypeB: progTypeB,
          progressionIncrementA: incA,
          progressionIncrementB: incB,
          progressionMinRepsA: minRepsA,
          progressionMaxRepsA: maxRepsA,
          progressionMinRepsB: minRepsB,
          progressionMaxRepsB: maxRepsB,
        ));
      }
    }

    if (currentSection != null) {
      parsedSections.add(RoutineSection(
        id: currentSection.id,
        title: currentSection.title,
        subtitle: currentSection.subtitle,
        exercises: List.unmodifiable(currentExercises),
      ));
    } else if (currentExercises.isNotEmpty) {
      // Routine had exercises without explicit sections -> wrap in single section
      parsedSections.add(RoutineSection(
        id: 'sec_root',
        title: routine.name.isNotEmpty ? routine.name : 'Full Workout',
        exercises: List.unmodifiable(currentExercises),
      ));
    }

    return ParsedRoutine(
      id: routine.id,
      name: routine.name,
      description: routine.description,
      sections: parsedSections,
      graphState: parsedGraphState,
    );
  }

RoutineSection _sectionFromResolvedDay(ResolvedWorkoutDay day) {
    final exercises = <RoutineExercise>[];

    for (final item in day.items) {
      if (item.type == 'rest') {
        if (exercises.isNotEmpty && item.restSeconds != null && item.restSeconds! > 0) {
          final prev = exercises.removeLast();
          exercises.add(RoutineExercise(
            blockClientId: prev.blockClientId,
            nodeTypeSlug: prev.nodeTypeSlug,
            name: prev.name,
            exerciseSlug: prev.exerciseSlug,
            sets: prev.sets,
            reps: prev.reps,
            targetLoad: prev.targetLoad,
            restSeconds: item.restSeconds!,
            progressionType: prev.progressionType,
            progressionIncrement: prev.progressionIncrement,
            progressionMinReps: prev.progressionMinReps,
            progressionMaxReps: prev.progressionMaxReps,
            progressionRule: prev.progressionRule,
            equipmentCap: prev.equipmentCap,
            atEquipmentCap: prev.atEquipmentCap,
            warmupSets: prev.warmupSets,
            durationSeconds: prev.durationSeconds,
            targetRpe: prev.targetRpe,
            notes: prev.notes,
            isGraphResolved: prev.isGraphResolved,
            exerciseAName: prev.exerciseAName,
            exerciseASlug: prev.exerciseASlug,
            exerciseBName: prev.exerciseBName,
            exerciseBSlug: prev.exerciseBSlug,
            targetLoadA: prev.targetLoadA,
            targetLoadB: prev.targetLoadB,
            repsA: prev.repsA,
            repsB: prev.repsB,
            progressionMinRepsA: prev.progressionMinRepsA,
            progressionMaxRepsA: prev.progressionMaxRepsA,
            progressionMinRepsB: prev.progressionMinRepsB,
            progressionMaxRepsB: prev.progressionMaxRepsB,
          ));
        }
        continue;
      }

      if (item.type == 'superset') {
        final exA = item.exerciseAName?.trim() ?? 'Exercise A';
        final exB = item.exerciseBName?.trim() ?? 'Exercise B';
        final repsA = item.repsA ?? '10';
        final repsB = item.repsB ?? '10';
        exercises.add(RoutineExercise(
          blockClientId: item.nodeId,
          nodeTypeSlug: 'superset',
          name: '$exA + $exB',
          sets: item.sets ?? 3,
          reps: '$repsA / $repsB',
          targetLoad: item.targetLoadA ?? 0.0,
          restSeconds: item.restSeconds ?? 90,
          atEquipmentCap: item.atEquipmentCapA || item.atEquipmentCapB,
          notes: item.notes,
          isGraphResolved: true,
          exerciseAName: exA,
          exerciseASlug: item.exerciseASlug,
          exerciseBName: exB,
          exerciseBSlug: item.exerciseBSlug,
          targetLoadA: item.targetLoadA ?? 0.0,
          targetLoadB: item.targetLoadB ?? 0.0,
          repsA: repsA,
          repsB: repsB,
          progressionMinRepsA: item.minRepsA,
          progressionMaxRepsA: item.maxRepsA,
          progressionMinRepsB: item.minRepsB,
          progressionMaxRepsB: item.maxRepsB,
        ));
        continue;
      }

      if (item.type == 'exercise_timed') {
        final dur = item.duration ?? 60;
        exercises.add(RoutineExercise(
          blockClientId: item.nodeId,
          nodeTypeSlug: 'exercise_timed',
          name: item.exerciseName?.trim().isNotEmpty == true
              ? item.exerciseName!.trim()
              : 'Timed Hold',
          exerciseSlug: item.exerciseSlug,
          sets: item.sets ?? 1,
          reps: '${dur}s',
          targetLoad: item.targetLoad ?? 0.0,
          restSeconds: item.restSeconds ?? 60,
          durationSeconds: dur,
          notes: item.notes,
          isGraphResolved: true,
        ));
        continue;
      }

      exercises.add(RoutineExercise(
        blockClientId: item.nodeId,
        nodeTypeSlug: 'exercise',
        name: item.exerciseName?.trim().isNotEmpty == true
            ? item.exerciseName!.trim()
            : 'Exercise',
        exerciseSlug: item.exerciseSlug,
        sets: item.sets ?? 3,
        reps: item.targetReps?.isNotEmpty == true ? item.targetReps! : '5',
        targetLoad: item.targetLoad ?? 0.0,
        restSeconds: item.restSeconds ?? 90,
        progressionMinReps: item.minReps,
        progressionMaxReps: item.maxReps,
        equipmentCap: item.equipmentCap,
        atEquipmentCap: item.atEquipmentCap,
        warmupSets: item.warmupSets,
        targetRpe: item.targetRpe,
        notes: item.notes,
        isGraphResolved: true,
      ));
    }

    return RoutineSection(
      id: day.dayId,
      title: day.dayName.isNotEmpty ? day.dayName : day.dayId,
      subtitle: day.subtitle,
      exercises: List.unmodifiable(exercises),
    );
  }
