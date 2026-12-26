part of 'routine_model.dart';

/// Defensive parser for canonical RepEngine Routine JSON v1 and external AI formats
@immutable
class CanonicalRoutineImport {
  final String name;
  final String description;
  final List<RoutineSection> sections;

  const CanonicalRoutineImport({
    required this.name,
    this.description = '',
    required this.sections,
  });

  static CanonicalRoutineImport parse(String jsonString) {
    if (jsonString.trim().isEmpty) {
      throw const FormatException('JSON content is empty.');
    }

    final dynamic decoded = jsonDecode(jsonString);
    if (decoded is! Map<String, dynamic>) {
      throw const FormatException('Root JSON must be an object.');
    }

    final name = decoded['name']?.toString() ??
        decoded['routine_name']?.toString() ??
        'Imported Routine';
    final description = decoded['description']?.toString() ?? '';

    final rawSections = decoded['sections'] ?? decoded['days'];
    final sections = <RoutineSection>[];

    if (rawSections is List) {
      for (var sIdx = 0; sIdx < rawSections.length; sIdx++) {
        final secRaw = rawSections[sIdx];
        if (secRaw is! Map<String, dynamic>) continue;

        final secTitle = secRaw['title']?.toString() ?? 'Day ${sIdx + 1}';
        final secSubtitle = secRaw['subtitle']?.toString() ?? '';
        final rawBlocks = secRaw['blocks'] ?? secRaw['exercises'];
        final exercises = <RoutineExercise>[];

        if (rawBlocks is List) {
          for (var bIdx = 0; bIdx < rawBlocks.length; bIdx++) {
            final b = rawBlocks[bIdx];
            if (b is! Map<String, dynamic>) continue;

            final type = b['type']?.toString() ?? b['node_type_slug']?.toString() ?? 'exercise';
            if (type == 'rest' || type == 'section') continue;

            final isSuperset = type == 'superset' ||
                (b['exercise_a_name'] != null && b['exercise_b_name'] != null);

            String exName;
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

            if (isSuperset) {
              exAName = b['exercise_a_name']?.toString().trim();
              exBName = b['exercise_b_name']?.toString().trim();
              exName = '${exAName ?? "Exercise A"} + ${exBName ?? "Exercise B"}';
              repsA = b['reps_a']?.toString() ?? b['reps']?.toString();
              repsB = b['reps_b']?.toString() ?? b['reps']?.toString();
              loadA = double.tryParse(b['start_load_a']?.toString() ?? b['load_value_a']?.toString() ?? b['load_a']?.toString() ?? '');
              loadB = double.tryParse(b['start_load_b']?.toString() ?? b['load_value_b']?.toString() ?? b['load_b']?.toString() ?? '');
              progTypeA = b['progression_type_a']?.toString();
              progTypeB = b['progression_type_b']?.toString();
              incA = double.tryParse(b['increment_a']?.toString() ?? '');
              incB = double.tryParse(b['increment_b']?.toString() ?? '');
              minRepsA = int.tryParse(b['min_reps_a']?.toString() ?? '');
              maxRepsA = int.tryParse(b['max_reps_a']?.toString() ?? '');
              minRepsB = int.tryParse(b['min_reps_b']?.toString() ?? '');
              maxRepsB = int.tryParse(b['max_reps_b']?.toString() ?? '');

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
            } else {
              exName = b['exercise_name']?.toString() ??
                  b['name']?.toString() ??
                  'Exercise ${exercises.length + 1}';
            }

            final sets = int.tryParse(b['sets']?.toString() ?? '') ?? 3;
            final reps = isSuperset && repsA != null && repsB != null
                ? '$repsA / $repsB'
                : (b['reps']?.toString() ?? '5');
            final load = isSuperset
                ? (loadA ?? 0.0)
                : (double.tryParse(
                        b['target_load']?.toString() ??
                            b['load_value']?.toString() ??
                            b['start_load']?.toString() ??
                            b['load']?.toString() ??
                            '') ??
                    0.0);
            final rest = int.tryParse(b['rest_seconds']?.toString() ?? '') ?? 90;

            final prog = b['progression'] as Map<String, dynamic>?;
            final progType = prog?['type']?.toString() ??
                (type == 'linear_progression' || b['increment'] != null ? 'linear' : null);
            final progInc = double.tryParse(
                prog?['increment']?.toString() ?? b['increment']?.toString() ?? '');
            var minR = int.tryParse(prog?['min_reps']?.toString() ?? b['min_reps']?.toString() ?? '');
            var maxR = int.tryParse(prog?['max_reps']?.toString() ?? b['max_reps']?.toString() ?? '');
            final rule = prog?['rule']?.toString() ??
                prog?['progression_rule']?.toString() ??
                b['progression_rule']?.toString();

            if (progType == 'double' || (minR == null && reps.contains('-'))) {
              final rangeMatch = RegExp(r'(\d+)\s*[-–]\s*(\d+)').firstMatch(reps);
              if (rangeMatch != null) {
                minR ??= int.tryParse(rangeMatch.group(1)!);
                maxR ??= int.tryParse(rangeMatch.group(2)!);
              }
            }

            exercises.add(RoutineExercise(
              blockClientId: 'blk_${sIdx}_$bIdx',
              nodeTypeSlug: type,
              name: exName,
              sets: sets,
              reps: reps,
              targetLoad: load,
              restSeconds: rest,
              progressionType: progType,
              progressionIncrement: progInc,
              progressionMinReps: minR,
              progressionMaxReps: maxR,
              progressionRule: rule,
              exerciseAName: exAName,
              exerciseBName: exBName,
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

        sections.add(RoutineSection(
          id: 'sec_${sIdx + 1}',
          title: secTitle,
          subtitle: secSubtitle,
          exercises: exercises,
        ));
      }
    }

    if (sections.isEmpty) {
      throw const FormatException('No valid workout days or exercises found in JSON.');
    }

    return CanonicalRoutineImport(
      name: name,
      description: description,
      sections: sections,
    );
  }

  ParsedRoutine toParsedRoutine([int id = 0]) {
    return ParsedRoutine(
      id: id,
      name: name,
      description: description,
      sections: sections,
    );
  }
}
