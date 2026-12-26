import 'dart:convert';
import 'package:drift/drift.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:repengine_core/repengine_core.dart';

import '../../../core/database/app_database.dart';
import '../../../core/database/database_provider.dart';
import '../domain/routine_model.dart';

part 'workout_repository_progression.dart';
part 'workout_repository_sync.dart';
part 'workout_repository_routines.dart';

class ProgressionSuggestion {
  final double load;
  final int reps;
  final String? reasoning;
  final bool isProgressed;
  final double? loadB;
  final int? repsB;
  final String? displayText;

  const ProgressionSuggestion({
    required this.load,
    required this.reps,
    this.reasoning,
    this.isProgressed = false,
    this.loadB,
    this.repsB,
    this.displayText,
  });

  /// Formatted representation for display in HUD (e.g. "0 / 35 kg" or "100 kg")
  String get formattedLoad {
    if (displayText != null && displayText!.isNotEmpty) return displayText!;
    if (loadB != null) {
      final strA = load % 1 == 0 ? load.toInt().toString() : load.toStringAsFixed(1);
      final strB = loadB! % 1 == 0 ? loadB!.toInt().toString() : loadB!.toStringAsFixed(1);
      return '$strA / $strB kg';
    }
    final str = load % 1 == 0 ? load.toInt().toString() : load.toStringAsFixed(1);
    return '$str kg';
  }
}

final workoutRepositoryProvider = Provider<WorkoutRepository>((ref) {
  return WorkoutRepository(ref.watch(appDatabaseProvider));
});

class WorkoutRepository {
  final AppDatabase _db;

  WorkoutRepository(this._db);

  // ==========================================
  // REACTIVE STREAMS (Real-time UI listening)
  // ==========================================

  /// Listens to the currently active workout session.
  /// If the user closes and reopens the app, the UI immediately restores active state.
  Stream<WorkoutSessionData?> watchActiveSession() {
    return (_db.select(_db.workoutSessionsTable)
          ..where((t) => t.status.equals('active'))
          ..limit(1))
        .watchSingleOrNull();
  }

  /// Listens to all sets logged for a session in order of completion.
  Stream<List<WorkoutSetLogData>> watchSessionLogs(String sessionClientId) {
    return (_db.select(_db.workoutSetLogsTable)
          ..where((t) => t.sessionClientId.equals(sessionClientId))
          ..orderBy([(t) => OrderingTerm.asc(t.setIndex)]))
        .watch();
  }

  /// Listens to the count of pending mutations in the sync queue.
  /// The UI uses this for the sync badge ("3 pending" or "Synced").
  Stream<int> watchPendingSyncCount() {
    final countExp = _db.syncQueueTable.id.count();
    final query = _db.selectOnly(_db.syncQueueTable)
      ..addColumns([countExp])
      ..where(_db.syncQueueTable.status.equals('pending'));

    return query.map((row) => row.read(countExp) ?? 0).watchSingle();
  }

  /// Returns stream of all outbox queue items for inspection and diagnostics.
  Stream<List<SyncQueueData>> watchSyncQueue() {
    return (_db.select(_db.syncQueueTable)
          ..orderBy([(t) => OrderingTerm.desc(t.createdAt)]))
        .watch();
  }

  /// Listens to all completed workout sessions ordered by startedAt DESC.
  Stream<List<WorkoutSessionData>> watchCompletedSessions() {
    return (_db.select(_db.workoutSessionsTable)
          ..where((t) => t.status.equals('completed'))
          ..orderBy([(t) => OrderingTerm.desc(t.startedAt)]))
        .watch();
  }

  /// Retrieves all set logs for a given session.
  Future<List<WorkoutSetLogData>> getSessionLogs(String sessionClientId) {
    return (_db.select(_db.workoutSetLogsTable)
          ..where((t) => t.sessionClientId.equals(sessionClientId))
          ..orderBy([(t) => OrderingTerm.asc(t.setIndex)]))
        .get();
  }

  /// Deletes a completed session and its associated logs from local storage.
  Future<void> deleteCompletedSession(String sessionClientId) {
    return abandonSession(sessionClientId, deleteSession: true);
  }

  // ==========================================
  // ATOMIC OPERATIONS (Local Storage + Outbox)
  // ==========================================

  /// Starts a new workout session and enqueues for synchronization.
  Future<WorkoutSessionData> startSession({
    required String clientId,
    required int workflowId,
    required String sectionId,
    required String sectionTitle,
    required DateTime startedAt,
  }) async {
    return _db.transaction(() async {
      // 1. Write session locally to SQLite
      final sessionCompanion = WorkoutSessionsTableCompanion.insert(
        clientId: clientId,
        workflowId: workflowId,
        sectionId: sectionId,
        sectionTitle: sectionTitle,
        status: const Value('active'),
        startedAt: startedAt,
      );

      final sessionId =
          await _db.into(_db.workoutSessionsTable).insert(sessionCompanion);

      // 2. Write mutation to Outbox queue (sync_queue)
      final payload = jsonEncode({
        'client_id': clientId,
        'workflow_id': workflowId,
        'section_id': sectionId,
        'section_title': sectionTitle,
        'status': 'active',
        'started_at': startedAt.toUtc().toIso8601String(),
      });

      await _db.into(_db.syncQueueTable).insert(
            SyncQueueTableCompanion.insert(
              entityClientId: clientId,
              entityType: 'session',
              action: 'CREATE',
              payload: payload,
              createdAt: DateTime.now().toUtc(),
            ),
          );

      return (_db.select(_db.workoutSessionsTable)
            ..where((t) => t.id.equals(sessionId)))
          .getSingle();
    });
  }

  /// Logs a completed set and enqueues for synchronization.
  Future<WorkoutSetLogData> logSet({
    required String clientId,
    required String sessionClientId,
    required String blockClientId,
    required String nodeTypeSlug,
    required int setIndex,
    required String prescribedReps,
    required String prescribedLoad,
    required String actualReps,
    required String actualLoad,
    required String actualRpe,
    required bool completed,
    required DateTime createdAt,
  }) async {
    return _db.transaction(() async {
      // 1. Save set to local SQLite
      final setCompanion = WorkoutSetLogsTableCompanion.insert(
        clientId: clientId,
        sessionClientId: sessionClientId,
        blockClientId: blockClientId,
        nodeTypeSlug: nodeTypeSlug,
        setIndex: setIndex,
        prescribedReps: Value(prescribedReps),
        prescribedLoad: Value(prescribedLoad),
        actualReps: Value(actualReps),
        actualLoad: Value(actualLoad),
        actualRpe: Value(actualRpe),
        completed: Value(completed),
        createdAt: createdAt,
      );

      final logId =
          await _db.into(_db.workoutSetLogsTable).insert(setCompanion);

      // 2. Enqueue atomic mutation to sync_queue
      final payload = jsonEncode({
        'client_id': clientId,
        'session_client_id': sessionClientId,
        'block_client_id': blockClientId,
        'node_type_slug': nodeTypeSlug,
        'set_index': setIndex,
        'prescribed_reps': prescribedReps,
        'prescribed_load': prescribedLoad,
        'actual_reps': actualReps,
        'actual_load': actualLoad,
        'actual_rpe': actualRpe,
        'completed': completed,
        'created_at': createdAt.toUtc().toIso8601String(),
      });

      await _db.into(_db.syncQueueTable).insert(
            SyncQueueTableCompanion.insert(
              entityClientId: clientId,
              entityType: 'set_log',
              action: 'CREATE',
              payload: payload,
              createdAt: DateTime.now().toUtc(),
            ),
          );

      return (_db.select(_db.workoutSetLogsTable)
            ..where((t) => t.id.equals(logId)))
          .getSingle();
    });
  }

  /// Completes active workout session.
  Future<void> completeSession(String sessionClientId, {DateTime? completedAt}) async {
    await _db.transaction(() async {
      final now = completedAt?.toUtc() ?? DateTime.now().toUtc();

      await (_db.update(_db.workoutSessionsTable)
            ..where((t) => t.clientId.equals(sessionClientId)))
          .write(
        WorkoutSessionsTableCompanion(
          status: const Value('completed'),
          completedAt: Value(now),
        ),
      );

      final existing = await (_db.select(_db.workoutSessionsTable)
            ..where((t) => t.clientId.equals(sessionClientId)))
          .getSingleOrNull();

      await _db.into(_db.syncQueueTable).insert(
            SyncQueueTableCompanion.insert(
              entityClientId: sessionClientId,
              entityType: 'session',
              action: 'UPDATE',
              payload: jsonEncode({
                'client_id': sessionClientId,
                'workflow_id': existing?.workflowId ?? 0,
                'section_id': existing?.sectionId ?? '',
                'section_title': existing?.sectionTitle ?? '',
                'status': 'completed',
                'started_at': existing?.startedAt.toUtc().toIso8601String() ?? now.toIso8601String(),
                'completed_at': now.toIso8601String(),
              }),
              createdAt: now,
            ),
          );
    });
  }

  /// Abandons an active workout session.
  ///
  /// Discards all logged sets for this session, cleans pending mutations
  /// from the sync outbox ([SyncQueueTable]) so incomplete data is never sent to the backend,
  /// and deletes the session row from SQLite (or marks as 'abandoned' if [deleteSession] is false).
  Future<void> abandonSession(String sessionClientId, {bool deleteSession = true}) async {
    await _db.transaction(() async {
      // 1. Collect all set log client IDs belonging to this session
      final sessionSets = await (_db.select(_db.workoutSetLogsTable)
            ..where((t) => t.sessionClientId.equals(sessionClientId)))
          .get();
      final setClientIds = sessionSets.map((s) => s.clientId).toList();

      // 2. Remove pending mutations for this session and its set logs from sync_queue
      final clientIdsToRemove = [sessionClientId, ...setClientIds];
      await (_db.delete(_db.syncQueueTable)
            ..where((t) => t.entityClientId.isIn(clientIdsToRemove)))
          .go();

      // 3. Purge all set logs for this session
      await (_db.delete(_db.workoutSetLogsTable)
            ..where((t) => t.sessionClientId.equals(sessionClientId)))
          .go();

      // 4. Delete the session or mark as abandoned
      if (deleteSession) {
        await (_db.delete(_db.workoutSessionsTable)
              ..where((t) => t.clientId.equals(sessionClientId)))
            .go();
      } else {
        await (_db.update(_db.workoutSessionsTable)
              ..where((t) => t.clientId.equals(sessionClientId)))
            .write(
          WorkoutSessionsTableCompanion(
            status: const Value('abandoned'),
            completedAt: Value(DateTime.now().toUtc()),
          ),
        );
      }
    });
  }

  double _parseLoadValue(String? raw, double fallback, {int partIndex = 0}) {
    if (raw == null || raw.trim().isEmpty) return fallback;
    if (raw.contains('/')) {
      final parts = raw.split('/');
      final part = (partIndex >= 0 && partIndex < parts.length)
          ? parts[partIndex]
          : parts.first;
      final cleanedPart = part.replaceAll(RegExp(r'[^\d.]'), '').trim();
      return double.tryParse(cleanedPart) ?? fallback;
    }
    final cleaned = raw.replaceAll(RegExp(r'[^\d.]'), '').trim();
    return double.tryParse(cleaned) ?? fallback;
  }

  /// Listens to all routines saved locally in SQLite in real time.
  Stream<List<Routine>> watchRoutines() {
    return (_db.select(_db.routinesTable)
          ..orderBy([(t) => OrderingTerm.asc(t.name)]))
        .watch();
  }

  /// Listens to all progression states for a workflow in SQLite.
  Stream<List<ProgressionStateRow>> watchProgressionStates(int workflowId) {
    return (_db.select(_db.progressionStatesTable)
          ..where((t) => t.workflowId.equals(workflowId))
          ..orderBy([(t) => OrderingTerm.asc(t.blockKey)]))
        .watch();
  }
}
