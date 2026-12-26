part of 'workout_repository.dart';

extension WorkoutRepositoryRoutines on WorkoutRepository {
  /// Updates the template blocks of a routine in local SQLite with modified exercises and loads.
  /// Also enqueues an UPDATE mutation in the sync queue for cloud replication.
  Future<void> updateRoutineSectionExercises({
    required int routineId,
    required String sectionId,
    required List<RoutineExercise> updatedExercises,
  }) async {
    await _db.transaction(() async {
      final routine = await (_db.select(_db.routinesTable)
            ..where((t) => t.id.equals(routineId))
            ..limit(1))
          .getSingleOrNull();

      if (routine == null) return;

      List<dynamic> blockList = [];
      try {
        if (routine.blocksJson.isNotEmpty && routine.blocksJson != '[]') {
          blockList = jsonDecode(routine.blocksJson) as List<dynamic>;
        }
      } catch (_) {
        blockList = [];
      }

      // If routine had default/empty blocks, construct from ParsedRoutine
      if (blockList.isEmpty) {
        final parsed = ParsedRoutine.fromRoutine(routine);
        final reconstructedBlocks = <Map<String, dynamic>>[];
        for (final sec in parsed.sections) {
          reconstructedBlocks.add({
            'id': sec.id,
            'node_type_slug': 'section',
            'data': {'title': sec.title, 'subtitle': sec.subtitle},
          });
          final exercisesToUse = sec.id == sectionId ? updatedExercises : sec.exercises;
          for (final ex in exercisesToUse) {
            reconstructedBlocks.add({
              'id': ex.blockClientId,
              'node_type_slug': ex.nodeTypeSlug,
              'data': {
                'exercise_name': ex.name,
                'sets': ex.sets,
                'reps': ex.reps,
                'load': ex.targetLoad,
                'rest_seconds': ex.restSeconds,
              },
            });
          }
        }
        blockList = reconstructedBlocks;
      } else {
        // Find existing section block index
        int sectionIndex = -1;
        for (var i = 0; i < blockList.length; i++) {
          final b = blockList[i] as Map<String, dynamic>;
          if (b['id']?.toString() == sectionId ||
              (b['node_type_slug'] == 'section' && b['id']?.toString() == sectionId)) {
            sectionIndex = i;
            break;
          }
        }

        if (sectionIndex != -1) {
          // Find boundary of next section
          int nextSectionIndex = blockList.length;
          for (var i = sectionIndex + 1; i < blockList.length; i++) {
            final b = blockList[i] as Map<String, dynamic>;
            if (b['node_type_slug'] == 'section') {
              nextSectionIndex = i;
              break;
            }
          }

          // Build new exercise blocks for this section
          final newExerciseBlocks = updatedExercises.map((ex) {
            final dataMap = <String, dynamic>{
              'exercise_name': ex.name,
              'sets': ex.sets,
              'reps': ex.reps,
              'load': ex.targetLoad,
              'rest_seconds': ex.restSeconds,
            };
            if (ex.isSuperset) {
              if (ex.exerciseAName != null) dataMap['exercise_a_name'] = ex.exerciseAName;
              if (ex.exerciseBName != null) dataMap['exercise_b_name'] = ex.exerciseBName;
              if (ex.repsA != null) dataMap['reps_a'] = ex.repsA;
              if (ex.repsB != null) dataMap['reps_b'] = ex.repsB;
              if (ex.targetLoadA != null) dataMap['start_load_a'] = ex.targetLoadA;
              if (ex.targetLoadB != null) dataMap['start_load_b'] = ex.targetLoadB;
              if (ex.progressionTypeA != null) dataMap['progression_type_a'] = ex.progressionTypeA;
              if (ex.progressionTypeB != null) dataMap['progression_type_b'] = ex.progressionTypeB;
              if (ex.progressionIncrementA != null) dataMap['increment_a'] = ex.progressionIncrementA;
              if (ex.progressionIncrementB != null) dataMap['increment_b'] = ex.progressionIncrementB;
              if (ex.progressionMinRepsA != null) dataMap['min_reps_a'] = ex.progressionMinRepsA;
              if (ex.progressionMaxRepsA != null) dataMap['max_reps_a'] = ex.progressionMaxRepsA;
              if (ex.progressionMinRepsB != null) dataMap['min_reps_b'] = ex.progressionMinRepsB;
              if (ex.progressionMaxRepsB != null) dataMap['max_reps_b'] = ex.progressionMaxRepsB;
            }
            if (ex.progressionType != null) {
              dataMap['progression'] = {
                'type': ex.progressionType,
                if (ex.progressionIncrement != null) 'increment': ex.progressionIncrement,
                if (ex.progressionMinReps != null) 'min_reps': ex.progressionMinReps,
                if (ex.progressionMaxReps != null) 'max_reps': ex.progressionMaxReps,
                if (ex.progressionRule != null) 'rule': ex.progressionRule,
              };
            }
            return {
              'id': ex.blockClientId,
              'node_type_slug': ex.nodeTypeSlug,
              'data': dataMap,
            };
          }).toList();

          // Replace old exercises in that section slice
          final beforeSection = blockList.sublist(0, sectionIndex + 1);
          final afterSection = blockList.sublist(nextSectionIndex);
          blockList = [...beforeSection, ...newExerciseBlocks, ...afterSection];
        }
      }

      final newBlocksJson = jsonEncode(blockList);
      final now = DateTime.now().toUtc();

      // Update matching resolved day locally for immediate in-workout reflection
      var updatedResolvedDaysJson = routine.resolvedDaysJson;
      try {
        if (routine.resolvedDaysJson.isNotEmpty &&
            routine.resolvedDaysJson != '[]') {
          final decodedDays =
              (jsonDecode(routine.resolvedDaysJson) as List<dynamic>)
                  .whereType<Map<String, dynamic>>()
                  .map(ResolvedWorkoutDay.fromJson)
                  .toList();
          final dayIndex = decodedDays.indexWhere((d) => d.dayId == sectionId);
          if (dayIndex != -1) {
            final existingDay = decodedDays[dayIndex];
            final updatedItems = updatedExercises.map((ex) {
              return ResolvedWorkoutItem(
                nodeId: ex.blockClientId,
                type: ex.isSuperset
                    ? 'superset'
                    : (ex.nodeTypeSlug == 'exercise_timed'
                        ? 'exercise_timed'
                        : 'exercise'),
                exerciseName: ex.isSuperset ? null : ex.name,
                exerciseSlug: ex.isSuperset ? null : ex.exerciseSlug,
                targetLoad: ex.isSuperset ? null : ex.targetLoad,
                sets: ex.sets,
                targetReps: ex.isSuperset ? null : ex.reps,
                minReps: ex.progressionMinReps,
                maxReps: ex.progressionMaxReps,
                restSeconds: ex.restSeconds,
                equipmentCap: ex.equipmentCap,
                atEquipmentCap: ex.atEquipmentCap,
                warmupSets: ex.warmupSets,
                duration: ex.durationSeconds,
                exerciseAName: ex.exerciseAName,
                exerciseASlug: ex.exerciseASlug,
                exerciseBName: ex.exerciseBName,
                exerciseBSlug: ex.exerciseBSlug,
                targetLoadA: ex.targetLoadA,
                targetLoadB: ex.targetLoadB,
                repsA: ex.repsA,
                repsB: ex.repsB,
              );
            }).toList();
            decodedDays[dayIndex] = ResolvedWorkoutDay(
              dayId: existingDay.dayId,
              dayName: existingDay.dayName,
              subtitle: existingDay.subtitle,
              estimatedMinutes: existingDay.estimatedMinutes,
              items: updatedItems,
            );
            updatedResolvedDaysJson =
                jsonEncode(decodedDays.map((d) => d.toJson()).toList());
          }
        }
      } catch (_) {}

      await (_db.update(_db.routinesTable)
            ..where((t) => t.id.equals(routineId)))
          .write(
        RoutinesTableCompanion(
          blocksJson: Value(newBlocksJson),
          resolvedDaysJson: Value(updatedResolvedDaysJson),
          updatedAt: Value(now),
        ),
      );
    });
  }

  /// Creates a new custom routine locally and enqueues it for sync.
  Future<Routine> createRoutine({
    required String name,
    String description = '',
    required List<RoutineSection> sections,
  }) async {
    return _db.transaction(() async {
      final now = DateTime.now().toUtc();

      // Determine unique local ID
      final existingRoutines = await _db.select(_db.routinesTable).get();
      int newId = 101;
      if (existingRoutines.isNotEmpty) {
        final maxId = existingRoutines.map((r) => r.id).reduce((a, b) => a > b ? a : b);
        newId = maxId + 1;
      }

      final blockList = <Map<String, dynamic>>[];
      int blockIndex = 1;
      for (final sec in sections) {
        final secId = sec.id.isNotEmpty ? sec.id : 'sec_${newId}_$blockIndex';
        blockList.add({
          'id': secId,
          'node_type_slug': 'section',
          'data': {
            'title': sec.title,
            'subtitle': sec.subtitle,
          },
        });
        blockIndex++;
        for (final ex in sec.exercises) {
          final exId = ex.blockClientId.isNotEmpty ? ex.blockClientId : 'blk_${newId}_$blockIndex';
          final exerciseData = <String, dynamic>{
            'exercise_name': ex.name,
            'sets': ex.sets,
            'reps': ex.reps,
            'load': ex.targetLoad,
            'rest_seconds': ex.restSeconds,
          };
          if (ex.progressionType != null) {
            exerciseData['progression'] = {
              'type': ex.progressionType,
              if (ex.progressionIncrement != null) 'increment': ex.progressionIncrement,
              if (ex.progressionMinReps != null) 'min_reps': ex.progressionMinReps,
              if (ex.progressionMaxReps != null) 'max_reps': ex.progressionMaxReps,
              if (ex.progressionRule != null) 'rule': ex.progressionRule,
            };
          }
          blockList.add({
            'id': exId,
            'node_type_slug': ex.nodeTypeSlug.isNotEmpty ? ex.nodeTypeSlug : 'exercise_custom',
            'data': exerciseData,
          });
          blockIndex++;
        }
      }

      final blocksJson = jsonEncode(blockList);

      await _db.into(_db.routinesTable).insert(
            RoutinesTableCompanion.insert(
              id: Value(newId),
              name: name,
              description: Value(description),
              blockCount: Value(blockList.length),
              isPublic: const Value(false),
              updatedAt: now,
              blocksJson: Value(blocksJson),
            ),
          );

      await _db.into(_db.syncQueueTable).insert(
            SyncQueueTableCompanion.insert(
              entityClientId: 'routine-$newId',
              entityType: 'workflow',
              action: 'CREATE',
              payload: jsonEncode({
                'id': newId,
                'name': name,
                'description': description,
                'blocks_json': blocksJson,
                'created_at': now.toIso8601String(),
                'updated_at': now.toIso8601String(),
              }),
              createdAt: now,
            ),
          );

      return (_db.select(_db.routinesTable)..where((t) => t.id.equals(newId))).getSingle();
    });
  }

  /// Updates an existing routine locally and enqueues it for sync.
  Future<void> updateRoutine({
    required int id,
    required String name,
    String description = '',
    required List<RoutineSection> sections,
  }) async {
    await _db.transaction(() async {
      final now = DateTime.now().toUtc();

      final blockList = <Map<String, dynamic>>[];
      int blockIndex = 1;
      for (final sec in sections) {
        final secId = sec.id.isNotEmpty ? sec.id : 'sec_${id}_$blockIndex';
        blockList.add({
          'id': secId,
          'node_type_slug': 'section',
          'data': {
            'title': sec.title,
            'subtitle': sec.subtitle,
          },
        });
        blockIndex++;
        for (final ex in sec.exercises) {
          final exId = ex.blockClientId.isNotEmpty ? ex.blockClientId : 'blk_${id}_$blockIndex';
          blockList.add({
            'id': exId,
            'node_type_slug': ex.nodeTypeSlug.isNotEmpty ? ex.nodeTypeSlug : 'exercise_custom',
            'data': {
              'exercise_name': ex.name,
              'sets': ex.sets,
              'reps': ex.reps,
              'load': ex.targetLoad,
              'rest_seconds': ex.restSeconds,
            },
          });
          blockIndex++;
        }
      }

      final blocksJson = jsonEncode(blockList);

      await (_db.update(_db.routinesTable)..where((t) => t.id.equals(id))).write(
        RoutinesTableCompanion(
          name: Value(name),
          description: Value(description),
          blockCount: Value(blockList.length),
          blocksJson: Value(blocksJson),
          updatedAt: Value(now),
        ),
      );

      await _db.into(_db.syncQueueTable).insert(
            SyncQueueTableCompanion.insert(
              entityClientId: 'routine-$id',
              entityType: 'workflow',
              action: 'UPDATE',
              payload: jsonEncode({
                'id': id,
                'name': name,
                'description': description,
                'blocks_json': blocksJson,
                'updated_at': now.toIso8601String(),
              }),
              createdAt: now,
            ),
          );
    });
  }

  /// Deletes a routine locally and enqueues deletion for sync.
  Future<void> deleteRoutine(int id) async {
    await _db.transaction(() async {
      final now = DateTime.now().toUtc();

      await (_db.delete(_db.routinesTable)..where((t) => t.id.equals(id))).go();

      await _db.into(_db.syncQueueTable).insert(
            SyncQueueTableCompanion.insert(
              entityClientId: 'routine-$id',
              entityType: 'workflow',
              action: 'DELETE',
              payload: jsonEncode({
                'id': id,
                'deleted_at': now.toIso8601String(),
              }),
              createdAt: now,
            ),
          );
    });
  }
}
