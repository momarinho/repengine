part of 'workout_repository.dart';

extension WorkoutRepositorySync on WorkoutRepository {
  /// Inserts or updates workflows received from server (Batch Upsert),
  /// including Graph Engine v2 resolved days and state snapshots.
  Future<void> upsertWorkflows(
    List<Workflow> workflows, {
    Map<int, List<ResolvedWorkoutDay>> resolvedDaysByWorkflow = const {},
    Map<int, GraphState> graphStatesByWorkflow = const {},
  }) async {
    if (workflows.isEmpty) return;

    await _db.batch((batch) {
      for (final workflow in workflows) {
        final blocksJson = jsonEncode(workflow.blocks.map((b) => b.toJson()).toList());
        final resolvedDays = resolvedDaysByWorkflow[workflow.id];
        final graphState = graphStatesByWorkflow[workflow.id];
        final resolvedDaysJson = resolvedDays != null
            ? jsonEncode(resolvedDays.map((d) => d.toJson()).toList())
            : '[]';
        final graphStateJson =
            graphState != null ? jsonEncode(graphState.toJson()) : '{}';

        batch.insert(
          _db.routinesTable,
          RoutinesTableCompanion.insert(
            id: Value(workflow.id),
            name: workflow.name,
            description: Value(workflow.description),
            blockCount: Value(workflow.blockCount),
            isPublic: Value(workflow.isPublic),
            updatedAt: workflow.updatedAt,
            blocksJson: Value(blocksJson),
            resolvedDaysJson: Value(resolvedDaysJson),
            graphStateJson: Value(graphStateJson),
          ),
          mode: InsertMode.insertOrReplace,
        );
      }
    });
  }

  /// Retrieves known server session IDs keyed by local session `client_id`.
  Future<Map<String, int>> getKnownSessionServerIds() async {
    final rows = await (_db.select(_db.workoutSessionsTable)
          ..where((t) => t.serverId.isNotNull()))
        .get();
    final map = <String, int>{};
    for (final row in rows) {
      if (row.serverId != null && row.serverId! > 0) {
        map[row.clientId] = row.serverId!;
      }
    }
    return map;
  }

  /// Persists server-assigned session IDs after a successful outbox push.
  Future<void> updateSessionServerIds(Map<String, int> clientToServerIds) async {
    if (clientToServerIds.isEmpty) return;
    await _db.transaction(() async {
      for (final entry in clientToServerIds.entries) {
        await (_db.update(_db.workoutSessionsTable)
              ..where((t) => t.clientId.equals(entry.key)))
            .write(WorkoutSessionsTableCompanion(serverId: Value(entry.value)));
      }
    });
  }

  /// Retrieves a routine by ID from local SQLite.
  Future<Routine?> getRoutineById(int id) {
    return (_db.select(_db.routinesTable)
          ..where((t) => t.id.equals(id))
          ..limit(1))
        .getSingleOrNull();
  }

  /// Removes routines from SQLite that were deleted on the server.
  Future<void> deleteWorkflows(List<int> ids) async {
    if (ids.isEmpty) return;

    await (_db.delete(_db.routinesTable)
          ..where((t) => t.id.isIn(ids)))
        .go();
  }

  /// Reconciles local routines with the full list of active workflows from server.
  /// Removes any routine no longer present on server and upserts all active ones.
  Future<void> reconcileWorkflows(
    List<Workflow> workflows, {
    Map<int, List<ResolvedWorkoutDay>> resolvedDaysByWorkflow = const {},
    Map<int, GraphState> graphStatesByWorkflow = const {},
  }) async {
    final activeIds = workflows.map((w) => w.id).toSet();
    if (activeIds.isNotEmpty) {
      await (_db.delete(_db.routinesTable)
            ..where((t) => t.id.isNotIn(activeIds)))
          .go();
    } else {
      await _db.delete(_db.routinesTable).go();
    }

    if (workflows.isNotEmpty) {
      await upsertWorkflows(
        workflows,
        resolvedDaysByWorkflow: resolvedDaysByWorkflow,
        graphStatesByWorkflow: graphStatesByWorkflow,
      );
    }
  }

  /// Clears all stored routines from SQLite.
  Future<void> clearRoutines() async {
    await _db.delete(_db.routinesTable).go();
  }

  /// Atomically purges confirmed mutations from the sync queue.
  Future<void> deleteQueueItemsByClientIds(List<String> clientIds) async {
    if (clientIds.isEmpty) return;

    await (_db.delete(_db.syncQueueTable)
          ..where((t) => t.entityClientId.isIn(clientIds)))
        .go();
  }

  // ==========================================
  // PROGRESSION STATES (Offline Continuity)
  // ==========================================

  /// Inserts or updates progression states received from server.
  Future<void> upsertProgressionStates(List<ProgressionState> states) async {
    if (states.isEmpty) return;

    await _db.batch((batch) {
      for (final state in states) {
        batch.insert(
          _db.progressionStatesTable,
          ProgressionStatesTableCompanion.insert(
            id: Value(state.id),
            workflowId: state.workflowId,
            workflowBlockId: Value(state.workflowBlockId),
            blockKey: state.blockKey,
            nodeTypeSlug: state.nodeTypeSlug,
            stateType: state.stateType,
            exerciseName: Value(state.exerciseName),
            outcome: state.outcome,
            currentLoad: Value(state.currentLoad),
            suggestedLoad: Value(state.suggestedLoad),
            currentWeek: Value(state.currentWeek),
            suggestedWeek: Value(state.suggestedWeek),
            summary: Value(state.summary),
            updatedAt: state.updatedAt,
          ),
          mode: InsertMode.insertOrReplace,
        );
      }
    });
  }

  /// Retrieves the current progression state for a block key or workflow block ID.
  Future<ProgressionStateRow?> getProgressionStateForBlock(String blockKeyOrId) async {
    final asInt = int.tryParse(blockKeyOrId);
    if (asInt != null) {
      final byBlockId = await (_db.select(_db.progressionStatesTable)
            ..where((t) => t.workflowBlockId.equals(asInt) | t.blockKey.equals(blockKeyOrId))
            ..limit(1))
          .getSingleOrNull();
      if (byBlockId != null) return byBlockId;
    }
    return (_db.select(_db.progressionStatesTable)
          ..where((t) => t.blockKey.equals(blockKeyOrId))
          ..limit(1))
        .getSingleOrNull();
  }

  /// Reconciles completed workout sessions and set logs fetched from server sync.
  Future<void> upsertHistoricalSessions(List<WorkoutSession> sessions) async {
    if (sessions.isEmpty) return;

    await _db.transaction(() async {
      for (final session in sessions) {
        final sessionClientId = session.clientId != null && session.clientId!.isNotEmpty
            ? session.clientId!
            : 'sess_server_${session.id}';

        final existing = await (_db.select(_db.workoutSessionsTable)
              ..where((t) =>
                  t.clientId.equals(sessionClientId) |
                  (session.id != null ? t.serverId.equals(session.id!) : const Constant(false)))
              ..limit(1))
            .getSingleOrNull();

        if (existing == null) {
          await _db.into(_db.workoutSessionsTable).insert(
                WorkoutSessionsTableCompanion.insert(
                  clientId: sessionClientId,
                  serverId: Value(session.id),
                  workflowId: session.workflowId,
                  sectionId: session.sectionId,
                  sectionTitle: session.sectionTitle,
                  status: Value(session.status),
                  startedAt: session.startedAt,
                  completedAt: Value(session.completedAt),
                ),
                mode: InsertMode.insertOrReplace,
              );
        }

        for (final log in session.logs) {
          final logClientId = log.clientId != null && log.clientId!.isNotEmpty
              ? log.clientId!
              : 'log_server_${log.id ?? '${session.id}_${log.setIndex}'}';

          final existingLog = await (_db.select(_db.workoutSetLogsTable)
                ..where((t) => t.clientId.equals(logClientId))
                ..limit(1))
              .getSingleOrNull();

          if (existingLog == null) {
            final effectiveBlockId = log.blockClientId.isNotEmpty
                ? log.blockClientId
                : (log.workflowBlockId?.toString() ?? '');

            await _db.into(_db.workoutSetLogsTable).insert(
                  WorkoutSetLogsTableCompanion.insert(
                    clientId: logClientId,
                    sessionClientId: existing?.clientId ?? sessionClientId,
                    serverId: Value(log.id),
                    blockClientId: effectiveBlockId,
                    nodeTypeSlug: log.nodeTypeSlug,
                    setIndex: log.setIndex,
                    prescribedReps: Value(log.prescribedReps),
                    prescribedLoad: Value(log.prescribedLoad),
                    actualReps: Value(log.actualReps),
                    actualLoad: Value(log.actualLoad),
                    actualRpe: Value(log.actualRpe),
                    completed: Value(log.completed),
                    createdAt: session.completedAt ?? session.startedAt,
                  ),
                  mode: InsertMode.insertOrReplace,
                );
          }
        }
      }
    });
  }
}
