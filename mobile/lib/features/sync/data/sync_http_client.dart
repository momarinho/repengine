import 'dart:convert';
import 'dart:io';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:http/http.dart' as http;
import 'package:repengine_core/repengine_core.dart';

import '../../../../core/network/server_config.dart';
import '../../auth/data/auth_repository.dart';

/// Direct HTTP client between Flutter Mobile and RepEngine Go Core API.
///
/// Works directly against Go Core (`http://host:8080`) or behind Nginx prod (`https://domain/api`).
class SyncHttpClient {
  final http.Client _client;
  final String _baseUrl;
  final String _authToken;

  SyncHttpClient({
    http.Client? client,
    required String baseUrl,
    this._authToken = 'dev-token',
  })  : _client = client ?? http.Client(),
        _baseUrl = baseUrl.replaceAll(RegExp(r'/+$'), '');

  Map<String, String> get _authHeaders => {
        'Authorization': 'Bearer $_authToken',
        'Accept': 'application/json',
      };

  /// Pulls active workflows, Graph Engine v2 states, resolved workout days,
  /// progression states, and recent session history directly from Go Core.
  Future<SyncPullResponse?> pullWorkflows({DateTime? lastSyncedAt}) async {
    final listUri = Uri.parse('$_baseUrl/workflows?limit=100');

    try {
      final listRes = await _client
          .get(listUri, headers: _authHeaders)
          .timeout(const Duration(seconds: 8));

      if (listRes.statusCode != HttpStatus.ok) {
        return null;
      }

      final listJson = jsonDecode(listRes.body) as Map<String, dynamic>;
      final rawList = listJson['data'] as List<dynamic>? ?? const [];

      final activeSummaries = rawList
          .whereType<Map<String, dynamic>>()
          .map(Workflow.fromJson)
          .where((w) => !w.isDeleted)
          .toList();

      final hydratedWorkflows = <Workflow>[];
      final allProgressionStates = <ProgressionState>[];
      final allSessions = <WorkoutSession>[];
      final resolvedDaysByWorkflow = <int, List<ResolvedWorkoutDay>>{};
      final graphStatesByWorkflow = <int, GraphState>{};

      await Future.wait(
        activeSummaries.map((summary) async {
          final detailed = await _fetchWorkflowDetail(summary);
          hydratedWorkflows.add(detailed);

          final results = await Future.wait([
            _fetchGraphState(detailed.id),
            _fetchProgressionStates(detailed.id),
            _fetchWorkflowSessions(detailed.id, limit: 20),
          ]);

          final graphState = results[0] as GraphState?;
          if (graphState != null) {
            graphStatesByWorkflow[detailed.id] = graphState;
          }
          allProgressionStates.addAll(results[1] as List<ProgressionState>);
          allSessions.addAll(results[2] as List<WorkoutSession>);

          final dayIds = extractDayIds(detailed.blocks);
          final resolvedDays = await _fetchResolvedDays(detailed.id, dayIds);
          if (resolvedDays.isNotEmpty) {
            resolvedDaysByWorkflow[detailed.id] = resolvedDays;
          }
        }),
      );

      return SyncPullResponse(
        updatedWorkflows: hydratedWorkflows,
        deletedWorkflowIds: const [],
        progressionStates: allProgressionStates,
        sessions: allSessions,
        resolvedDaysByWorkflow: resolvedDaysByWorkflow,
        graphStatesByWorkflow: graphStatesByWorkflow,
        serverTimestamp: DateTime.now().toUtc(),
      );
    } catch (_) {
      return null;
    }
  }

  /// Extracts canonical day IDs from workflow section blocks matching Web Graph Studio.
  static List<String> extractDayIds(List<WorkflowBlock> blocks) {
    final ids = <String>[];
    final seen = <String>{};
    var fallbackIdx = 1;
    for (final block in blocks) {
      if (block.nodeTypeSlug != 'section') continue;
      final nodeId = block.data['node_id']?.toString().trim();
      final dayId = block.data['day_id']?.toString().trim();
      final resolved = (nodeId != null && nodeId.isNotEmpty)
          ? nodeId
          : ((dayId != null && dayId.isNotEmpty) ? dayId : 'day_$fallbackIdx');
      fallbackIdx += 1;
      if (seen.add(resolved)) {
        ids.add(resolved);
      }
    }
    return ids;
  }

  Future<Workflow> _fetchWorkflowDetail(Workflow fallback) async {
    try {
      final res = await _client
          .get(Uri.parse('$_baseUrl/workflows/${fallback.id}'), headers: _authHeaders)
          .timeout(const Duration(seconds: 6));
      if (res.statusCode == HttpStatus.ok) {
        return Workflow.fromJson(jsonDecode(res.body) as Map<String, dynamic>);
      }
    } catch (_) {}
    return fallback;
  }

  Future<GraphState?> _fetchGraphState(int workflowId) async {
    try {
      final res = await _client
          .get(Uri.parse('$_baseUrl/workflows/$workflowId/graph/state'), headers: _authHeaders)
          .timeout(const Duration(seconds: 5));
      if (res.statusCode == HttpStatus.ok) {
        final decoded = jsonDecode(res.body);
        if (decoded is Map<String, dynamic>) {
          return GraphState.fromJson(decoded);
        }
      }
    } catch (_) {}
    return null;
  }

  Future<List<ResolvedWorkoutDay>> _fetchResolvedDays(
    int workflowId,
    List<String> dayIds,
  ) async {
    final targets = dayIds.isNotEmpty ? dayIds : const [''];
    final resolved = await Future.wait(
      targets.map((dayId) async {
        try {
          final uri = Uri.parse('$_baseUrl/workflows/$workflowId/graph/resolve-day').replace(
            queryParameters: dayId.isNotEmpty ? {'day_id': dayId} : null,
          );
          final res = await _client
              .get(uri, headers: _authHeaders)
              .timeout(const Duration(seconds: 5));
          if (res.statusCode == HttpStatus.ok) {
            final decoded = jsonDecode(res.body);
            if (decoded is Map<String, dynamic>) {
              final day = ResolvedWorkoutDay.fromJson(decoded);
              if (day.items.isNotEmpty || day.dayId.isNotEmpty) {
                return day;
              }
            }
          }
        } catch (_) {}
        return null;
      }),
    );

    final deduped = <String, ResolvedWorkoutDay>{};
    for (final day in resolved.whereType<ResolvedWorkoutDay>()) {
      deduped[day.dayId] = day;
    }
    return deduped.values.toList();
  }

  Future<List<ProgressionState>> _fetchProgressionStates(int workflowId) async {
    try {
      final res = await _client
          .get(Uri.parse('$_baseUrl/workflows/$workflowId/progression-states'), headers: _authHeaders)
          .timeout(const Duration(seconds: 5));
      if (res.statusCode == HttpStatus.ok) {
        final decoded = jsonDecode(res.body);
        if (decoded is List<dynamic>) {
          return decoded
              .whereType<Map<String, dynamic>>()
              .map(ProgressionState.fromJson)
              .toList();
        }
      }
    } catch (_) {}
    return const [];
  }

  Future<List<WorkoutSession>> _fetchWorkflowSessions(
    int workflowId, {
    int limit = 20,
  }) async {
    try {
      final res = await _client
          .get(Uri.parse('$_baseUrl/workflows/$workflowId/sessions?limit=$limit'), headers: _authHeaders)
          .timeout(const Duration(seconds: 5));
      if (res.statusCode == HttpStatus.ok) {
        final decoded = jsonDecode(res.body) as Map<String, dynamic>;
        final list = decoded['data'] as List<dynamic>? ?? const [];
        return list
            .whereType<Map<String, dynamic>>()
            .map(WorkoutSession.fromJson)
            .toList();
      }
    } catch (_) {}
    return const [];
  }

  /// Dispatches an offline batch of sessions and set logs directly to Go Core endpoints:
  /// 1. `POST /workflows/:id/sessions` (idempotent via `client_id`)
  /// 2. `POST /workout-sessions/:id/logs` (idempotent via `client_id`)
  /// 3. `POST /workout-sessions/:id/complete` or `/abandon` (triggers Graph Engine evaluation)
  Future<SyncPushResult?> pushMutations(
    SyncPushPayload payload, {
    Map<String, int> knownSessionServerIds = const {},
  }) async {
    if (payload.sessions.isEmpty && payload.setLogs.isEmpty) {
      return null;
    }

    try {
      final itemsResult = <SyncPushItemStatus>[];
      final sessionClientToServerId = Map<String, int>.from(knownSessionServerIds);

      // Deduplicate multiple queue rows for the same session clientId, keeping latest state
      final sessionsByClientId = <String, WorkoutSession>{};
      for (final s in payload.sessions) {
        final clientId = s.clientId ?? 'session-${s.id ?? s.startedAt.millisecondsSinceEpoch}';
        sessionsByClientId[clientId] = s;
      }

      // Sort sessions chronologically and run each session's full lifecycle
      // (Start -> Push its SetLogs -> Complete/Abandon) before starting the next session,
      // preventing Postgres active-session collisions across multiple queued offline days.
      final sortedEntries = sessionsByClientId.entries.toList()
        ..sort((a, b) => a.value.startedAt.compareTo(b.value.startedAt));

      final logsBySessionClientId = <String, List<WorkoutSetLog>>{};
      final orphanLogs = <WorkoutSetLog>[];
      for (final log in payload.setLogs) {
        final sCid = log.sessionClientId;
        if (sCid != null && sessionsByClientId.containsKey(sCid)) {
          logsBySessionClientId.putIfAbsent(sCid, () => []).add(log);
        } else {
          orphanLogs.add(log);
        }
      }

      Future<void> pushSingleSetLog(WorkoutSetLog log, int? targetSessionId) async {
        final logClientId = log.clientId ?? 'log-${log.id ?? log.setIndex}';
        if (targetSessionId == null || targetSessionId <= 0) {
          itemsResult.add(
            SyncPushItemStatus(
              clientId: logClientId,
              status: SyncItemStatus.conflictFlagged,
              message: 'Missing server session_id for offline set log',
            ),
          );
          return;
        }

        final logRes = await _client
            .post(
              Uri.parse('$_baseUrl/workout-sessions/$targetSessionId/logs'),
              headers: {
                ..._authHeaders,
                'Content-Type': 'application/json',
              },
              body: jsonEncode({
                if (log.workflowBlockId != null) 'workflow_block_id': log.workflowBlockId,
                'block_client_id': log.blockClientId,
                'node_type_slug': log.nodeTypeSlug,
                'set_index': log.setIndex,
                'prescribed_reps': log.prescribedReps,
                'prescribed_load': log.prescribedLoad,
                'prescribed_intensity': log.prescribedIntensity,
                'prescribed_rpe': log.prescribedRpe,
                'actual_reps': log.actualReps,
                'actual_load': log.actualLoad,
                'actual_rpe': log.actualRpe,
                'actual_rir': log.actualRir,
                'completed': log.completed,
                'notes': log.notes,
                'client_id': logClientId,
              }),
            )
            .timeout(const Duration(seconds: 8));

        if (logRes.statusCode == HttpStatus.created || logRes.statusCode == HttpStatus.ok) {
          final data = jsonDecode(logRes.body) as Map<String, dynamic>;
          itemsResult.add(
            SyncPushItemStatus(
              clientId: logClientId,
              status: SyncItemStatus.accepted,
              serverId: data['id'] as int?,
            ),
          );
        } else if (logRes.statusCode == HttpStatus.conflict) {
          itemsResult.add(
            SyncPushItemStatus(
              clientId: logClientId,
              status: SyncItemStatus.ignoredDuplicate,
              message: 'Set log already exists on server',
            ),
          );
        } else {
          itemsResult.add(
            SyncPushItemStatus(
              clientId: logClientId,
              status: SyncItemStatus.conflictFlagged,
              message: 'Server error ${logRes.statusCode}',
            ),
          );
        }
      }

      for (final entry in sortedEntries) {
        final clientId = entry.key;
        final session = entry.value;

        var serverId = (session.id != null && session.id! > 0)
            ? session.id
            : sessionClientToServerId[clientId];

        if (serverId == null || serverId <= 0) {
          final startRes = await _client
              .post(
                Uri.parse('$_baseUrl/workflows/${session.workflowId}/sessions'),
                headers: {
                  ..._authHeaders,
                  'Content-Type': 'application/json',
                },
                body: jsonEncode({
                  'section_id': session.sectionId,
                  'section_title': session.sectionTitle,
                  'client_id': clientId,
                }),
              )
              .timeout(const Duration(seconds: 8));

          if (startRes.statusCode == HttpStatus.created || startRes.statusCode == HttpStatus.ok) {
            final data = jsonDecode(startRes.body) as Map<String, dynamic>;
            serverId = data['id'] as int?;
            if (serverId != null && serverId > 0) {
              sessionClientToServerId[clientId] = serverId;
            }
            if (session.status == 'active') {
              itemsResult.add(
                SyncPushItemStatus(
                  clientId: clientId,
                  status: SyncItemStatus.accepted,
                  serverId: serverId,
                ),
              );
            }
          } else if (startRes.statusCode == HttpStatus.conflict) {
            itemsResult.add(
              SyncPushItemStatus(
                clientId: clientId,
                status: SyncItemStatus.ignoredDuplicate,
                message: 'Session already exists on server',
              ),
            );
          } else {
            itemsResult.add(
              SyncPushItemStatus(
                clientId: clientId,
                status: SyncItemStatus.conflictFlagged,
                message: 'Server error ${startRes.statusCode}',
              ),
            );
          }
        } else if (session.status == 'active') {
          itemsResult.add(
            SyncPushItemStatus(
              clientId: clientId,
              status: SyncItemStatus.accepted,
              serverId: serverId,
            ),
          );
        }

        // Forward set logs belonging to this session before completing it
        final sessionLogs = logsBySessionClientId[clientId] ?? const [];
        for (final log in sessionLogs) {
          await pushSingleSetLog(log, serverId);
        }

        // Complete or abandon session AFTER its set logs are recorded
        if (session.status == 'completed' || session.status == 'abandoned') {
          if (serverId == null || serverId <= 0) continue;

          final actionPath = session.status == 'completed' ? 'complete' : 'abandon';
          final finishRes = await _client
              .post(
                Uri.parse('$_baseUrl/workout-sessions/$serverId/$actionPath'),
                headers: {
                  ..._authHeaders,
                  'Content-Type': 'application/json',
                },
                body: jsonEncode({'notes': session.notes}),
              )
              .timeout(const Duration(seconds: 10));

          if (finishRes.statusCode == HttpStatus.ok || finishRes.statusCode == HttpStatus.created) {
            itemsResult.add(
              SyncPushItemStatus(
                clientId: clientId,
                status: SyncItemStatus.accepted,
                serverId: serverId,
              ),
            );
          } else {
            itemsResult.add(
              SyncPushItemStatus(
                clientId: clientId,
                status: SyncItemStatus.conflictFlagged,
                message: 'Failed to $actionPath session (${finishRes.statusCode})',
              ),
            );
          }
        }
      }

      // Forward any remaining logs whose session was already persisted previously
      for (final log in orphanLogs) {
        final targetSessionId = (log.sessionId != null && log.sessionId! > 0)
            ? log.sessionId
            : (log.sessionClientId != null ? sessionClientToServerId[log.sessionClientId!] : null);
        await pushSingleSetLog(log, targetSessionId);
      }

      return SyncPushResult(
        items: itemsResult,
        processedAt: DateTime.now().toUtc(),
      );
    } catch (_) {
      return null;
    }
  }
}

/// Global provider for SyncHttpClient watching dynamic server host and athlete JWT token.
final syncHttpClientProvider = Provider<SyncHttpClient>((ref) {
  final host = ref.watch(serverHostProvider);
  final authState = ref.watch(authStateProvider);
  final token = authState.token ?? 'dev-token';
  return SyncHttpClient(
    baseUrl: host,
    authToken: token,
  );
});
