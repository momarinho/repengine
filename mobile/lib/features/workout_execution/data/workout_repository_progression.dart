part of 'workout_repository.dart';

extension WorkoutRepositoryProgression on WorkoutRepository {
  /// Returns completed set logs from the most recent prior session matching [blockClientId]
  /// (scoped to [workflowId] and [sectionId]/[sectionTitle] when available).
  Future<List<WorkoutSetLogData>> getPreviousSessionLogsForBlock(
    String blockClientId, {
    int? workflowId,
    String? sectionId,
    String? sectionTitle,
    String? excludeSessionClientId,
  }) async {
    if ((sectionId != null && sectionId.isNotEmpty) ||
        (sectionTitle != null && sectionTitle.isNotEmpty) ||
        (workflowId != null && workflowId > 0)) {
      final pastSessionsQuery = _db.select(_db.workoutSessionsTable)
        ..where((s) {
          var expr = s.status.isNotValue('active');
          if (workflowId != null && workflowId > 0) {
            expr = expr & s.workflowId.equals(workflowId);
          }
          if (excludeSessionClientId != null && excludeSessionClientId.isNotEmpty) {
            expr = expr & s.clientId.isNotValue(excludeSessionClientId);
          }
          if (sectionId != null && sectionId.isNotEmpty) {
            expr = expr &
                (s.sectionId.equals(sectionId) |
                    (sectionTitle != null && sectionTitle.isNotEmpty
                        ? s.sectionTitle.equals(sectionTitle)
                        : const Constant(false)));
          } else if (sectionTitle != null && sectionTitle.isNotEmpty) {
            expr = expr & s.sectionTitle.equals(sectionTitle);
          }
          return expr;
        })
        ..orderBy([(s) => OrderingTerm.desc(s.startedAt), (s) => OrderingTerm.desc(s.id)]);

      final pastSessions = await pastSessionsQuery.get();
      for (final pastSession in pastSessions) {
        final sessionLogs = await (_db.select(_db.workoutSetLogsTable)
              ..where((t) =>
                  t.sessionClientId.equals(pastSession.clientId) &
                  t.blockClientId.equals(blockClientId) &
                  t.completed.equals(true))
              ..orderBy([(t) => OrderingTerm.asc(t.setIndex)]))
            .get();
        if (sessionLogs.isNotEmpty) return sessionLogs;
      }
      return [];
    }

    final allHistoricalLogs = await (_db.select(_db.workoutSetLogsTable)
          ..where((t) => t.blockClientId.equals(blockClientId) & t.completed.equals(true))
          ..orderBy([(t) => OrderingTerm.desc(t.createdAt)]))
        .get();

    final pastLogs = (excludeSessionClientId != null && excludeSessionClientId.isNotEmpty)
        ? allHistoricalLogs.where((l) => l.sessionClientId != excludeSessionClientId).toList()
        : allHistoricalLogs;

    if (pastLogs.isEmpty) return [];
    final lastSessionClientId = pastLogs.first.sessionClientId;
    return pastLogs
        .where((l) => l.sessionClientId == lastSessionClientId)
        .toList()
      ..sort((a, b) => a.setIndex.compareTo(b.setIndex));
  }

  /// Dynamically computes recommended load and repetitions for the next set in the block,
  /// strictly scoped to the active Day/Section to isolate progression curves across workout days.
  Future<ProgressionSuggestion> getSuggestedProgressionForBlock(
    String blockClientId, {
    String? sectionId,
    String? sectionTitle,
    double fallbackLoad = 100.0,
    double? fallbackLoadB,
    int fallbackReps = 5,
    int? fallbackRepsB,
    double loadIncrement = 2.5,
    String? progressionType,
    int? minReps,
    int? maxReps,
    bool isGraphResolved = false,
    bool atEquipmentCap = false,
    String? formattedLoad,
  }) async {
    final effectiveTargetReps = (progressionType == 'double' && minReps != null && minReps > 0)
        ? minReps
        : fallbackReps;

    // 1. Check if sets were already completed in the current active session
    final activeSession = await (_db.select(_db.workoutSessionsTable)
          ..where((t) => t.status.equals('active'))
          ..limit(1))
        .getSingleOrNull();

    if (activeSession != null) {
      final currentSessionSets = await (_db.select(_db.workoutSetLogsTable)
            ..where((t) =>
                t.sessionClientId.equals(activeSession.clientId) &
                t.blockClientId.equals(blockClientId) &
                t.completed.equals(true))
            ..orderBy([(t) => OrderingTerm.desc(t.setIndex)]))
          .get();

      if (currentSessionSets.isNotEmpty) {
        final lastSet = currentSessionSets.first;
        final rawActual = lastSet.actualLoad;
        final isSuperset = rawActual.contains('/') || lastSet.actualReps.contains('/');
        final load = _parseLoadValue(rawActual, fallbackLoad, partIndex: 0);
        final loadB = isSuperset ? _parseLoadValue(rawActual, fallbackLoadB ?? 0.0, partIndex: 1) : null;
        final reps = int.tryParse(lastSet.actualReps.split('/').first.trim()) ?? effectiveTargetReps;
        final repsB = isSuperset && lastSet.actualReps.contains('/')
            ? (int.tryParse(lastSet.actualReps.split('/')[1].trim()) ?? fallbackRepsB)
            : fallbackRepsB;
        return ProgressionSuggestion(
          load: load,
          loadB: loadB,
          reps: reps,
          repsB: repsB,
          reasoning: 'Maintaining load from previous set (#${lastSet.setIndex})',
          isProgressed: false,
          displayText: isSuperset ? rawActual : null,
        );
      }
    }

    if (isGraphResolved) {
      return ProgressionSuggestion(
        load: fallbackLoad,
        loadB: fallbackLoadB,
        reps: effectiveTargetReps,
        repsB: fallbackRepsB,
        reasoning: atEquipmentCap
            ? 'Equipment cap reached'
            : null,
        isProgressed: false,
        displayText: formattedLoad,
      );
    }

    // 2. Query historical completed sessions STRICTLY SCOPED to this Day / Section
    final lastSessionLogs = await getPreviousSessionLogsForBlock(
      blockClientId,
      sectionId: sectionId ?? activeSession?.sectionId,
      sectionTitle: sectionTitle ?? activeSession?.sectionTitle,
      excludeSessionClientId: activeSession?.clientId,
    );

    // 3. If no historical logs found for this Day/Section, check progression state or fallback
    if (lastSessionLogs.isEmpty) {
      final progressionState = await getProgressionStateForBlock(blockClientId);
      if (progressionState != null && progressionState.suggestedLoad != null) {
        final rawSugLoad = progressionState.suggestedLoad!;
        final isSuperset = rawSugLoad.contains('/');
        final syncedLoad = _parseLoadValue(rawSugLoad, fallbackLoad, partIndex: 0);
        final syncedLoadB = isSuperset ? _parseLoadValue(rawSugLoad, 0.0, partIndex: 1) : null;
        return ProgressionSuggestion(
          load: syncedLoad,
          loadB: syncedLoadB,
          reps: effectiveTargetReps,
          reasoning: progressionState.summary ?? 'Prescribed target load from coach',
          isProgressed: false,
          displayText: isSuperset ? rawSugLoad : null,
        );
      }

      return ProgressionSuggestion(
        load: fallbackLoad,
        reps: effectiveTargetReps,
        reasoning: progressionType == 'double'
            ? 'Starting double progression at target minimum ($effectiveTargetReps reps)'
            : 'Initial recommended load',
        isProgressed: false,
      );
    }

    // 4. Calculate progressive overload from previous session of THIS Day/Section
    double maxLoad = 0.0;
    int targetReps = effectiveTargetReps;
    double? lastRpe;
    bool anyFailed = false;

    for (final log in lastSessionLogs) {
      final load = _parseLoadValue(log.actualLoad, 0.0);
      if (load > maxLoad) maxLoad = load;
      final reps = int.tryParse(log.actualReps) ?? 0;
      final prescribed = int.tryParse(log.prescribedReps) ?? effectiveTargetReps;
      targetReps = prescribed;
      if (log.actualRpe.isNotEmpty) {
        final rpe = double.tryParse(log.actualRpe);
        if (rpe != null) lastRpe = rpe;
      }
      if (reps < prescribed) {
        anyFailed = true;
      }
    }

    final historicalSession = HistoricalSession(
      date: lastSessionLogs.first.createdAt,
      targetReps: targetReps,
      completedReps: anyFailed ? targetReps - 1 : targetReps,
      load: maxLoad > 0 ? maxLoad : fallbackLoad,
      rpe: lastRpe ?? 8.0,
      failed: anyFailed,
    );

    // Double progression handling
    if (progressionType == 'double' && minReps != null && maxReps != null) {
      if (!anyFailed && targetReps >= maxReps) {
        final newLoad = (maxLoad > 0 ? maxLoad : fallbackLoad) + loadIncrement;
        return ProgressionSuggestion(
          load: newLoad,
          reps: minReps,
          reasoning: 'Reached maximum reps ($maxReps). Increasing load by $loadIncrement kg and resetting to $minReps reps.',
          isProgressed: true,
        );
      } else if (!anyFailed) {
        final nextReps = (targetReps < maxReps) ? targetReps + 1 : targetReps;
        return ProgressionSuggestion(
          load: maxLoad > 0 ? maxLoad : fallbackLoad,
          reps: nextReps,
          reasoning: 'Target hit! Maintain load and aim for $nextReps reps next time (range: $minReps-$maxReps).',
          isProgressed: nextReps > targetReps,
        );
      } else {
        return ProgressionSuggestion(
          load: maxLoad > 0 ? maxLoad : fallbackLoad,
          reps: targetReps,
          reasoning: 'Target missed. Keep load and retry $targetReps reps.',
          isProgressed: false,
        );
      }
    }

    final autoregResult = AutoregulationEngine.evaluate(
      exerciseName: lastSessionLogs.first.nodeTypeSlug,
      sessions: [historicalSession],
      loadIncrement: loadIncrement,
    );

    return ProgressionSuggestion(
      load: autoregResult.recommendedLoad,
      reps: targetReps,
      reasoning: autoregResult.reasoning,
      isProgressed: autoregResult.recommendedLoad > maxLoad,
    );
  }

  // ==========================================
  // WORKFLOW & SYNC QUEUE OPERATIONS
  // ==========================================
}
