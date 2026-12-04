import 'dart:convert';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:repengine_core/repengine_core.dart';
import 'package:repengine_mobile/features/sync/data/sync_http_client.dart';

void main() {
  group('SyncHttpClient Direct Go API Tests', () {
    const testBaseUrl = 'https://repengine.app/api';
    const testToken = 'test-token-jwt';

    test('pullWorkflows fetches workflows, graph state, resolve-day, progression states, and sessions', () async {
      final mockClient = MockClient((request) async {
        expect(request.headers['authorization'], equals('Bearer $testToken'));

        if (request.method == 'GET' && request.url.path == '/api/workflows') {
          return http.Response(
            jsonEncode({
              'data': [
                {
                  'id': 1,
                  'user_id': 1,
                  'name': 'GZCLP Hybrid',
                  'description': '4-Day Linear Routine',
                  'is_public': false,
                  'created_at': '2026-10-01T10:00:00Z',
                  'updated_at': '2026-10-07T14:00:00Z',
                  'block_count': 2,
                }
              ],
            }),
            200,
          );
        }

        if (request.method == 'GET' && request.url.path == '/api/workflows/1') {
          return http.Response(
            jsonEncode({
              'id': 1,
              'user_id': 1,
              'name': 'GZCLP Hybrid',
              'description': '4-Day Linear Routine',
              'is_public': false,
              'created_at': '2026-10-01T10:00:00Z',
              'updated_at': '2026-10-07T14:00:00Z',
              'block_count': 2,
              'blocks': [
                {
                  'id': 10,
                  'workflow_id': 1,
                  'node_type_slug': 'section',
                  'position': 0,
                  'data': {'title': 'Day 1', 'node_id': 'day_1'},
                },
                {
                  'id': 11,
                  'workflow_id': 1,
                  'node_type_slug': 'exercise',
                  'position': 1,
                  'data': {
                    'exercise_name': 'Squat',
                    'exercise_slug': 'barbell_squat',
                    'sets': 5,
                    'reps': '3',
                    'load': 100,
                  },
                },
              ],
            }),
            200,
          );
        }

        if (request.method == 'GET' && request.url.path == '/api/workflows/1/graph/state') {
          return http.Response(
            jsonEncode({
              'current_day_id': 'day_1',
              'cycle_count': 2,
              'week_count': 3,
              'training_maxes': {'squat': 120.0},
              'exercise_states': {},
            }),
            200,
          );
        }

        if (request.method == 'GET' &&
            request.url.path == '/api/workflows/1/graph/resolve-day' &&
            request.url.queryParameters['day_id'] == 'day_1') {
          return http.Response(
            jsonEncode({
              'day_id': 'day_1',
              'day_name': 'Day 1',
              'subtitle': 'Heavy Lower',
              'items': [
                {
                  'node_id': 'ex_1',
                  'type': 'exercise',
                  'exercise_name': 'Squat',
                  'exercise_slug': 'barbell_squat',
                  'target_load': 105.0,
                  'sets': 5,
                  'target_reps': '3',
                  'rest_seconds': 180,
                }
              ],
            }),
            200,
          );
        }

        if (request.method == 'GET' && request.url.path == '/api/workflows/1/progression-states') {
          return http.Response(jsonEncode([]), 200);
        }

        if (request.method == 'GET' && request.url.path == '/api/workflows/1/sessions') {
          return http.Response(jsonEncode({'data': []}), 200);
        }

        return http.Response('Not Found: ${request.url}', 404);
      });

      final client = SyncHttpClient(
        client: mockClient,
        baseUrl: testBaseUrl,
        authToken: testToken,
      );

      final result = await client.pullWorkflows();

      expect(result, isNotNull);
      expect(result!.updatedWorkflows, hasLength(1));
      expect(result.updatedWorkflows.first.name, equals('GZCLP Hybrid'));
      expect(result.graphStatesByWorkflow[1]?.currentDayId, equals('day_1'));
      expect(result.graphStatesByWorkflow[1]?.cycleCount, equals(2));
      expect(result.resolvedDaysByWorkflow[1], hasLength(1));
      expect(result.resolvedDaysByWorkflow[1]!.first.items.first.targetLoad, equals(105.0));
      expect(result.resolvedDaysByWorkflow[1]!.first.items.first.exerciseSlug, equals('barbell_squat'));
    });

    test('pullWorkflows gracefully returns null when server returns 401', () async {
      final mockClient = MockClient((request) async {
        return http.Response('Unauthorized', 401);
      });

      final client = SyncHttpClient(
        client: mockClient,
        baseUrl: testBaseUrl,
        authToken: testToken,
      );

      final result = await client.pullWorkflows();
      expect(result, isNull);
    });

    test('pushMutations creates session, forwards set logs, and completes session on Go Core', () async {
      final calls = <String>[];

      final mockClient = MockClient((request) async {
        calls.add('${request.method} ${request.url.path}');
        expect(request.headers['authorization'], equals('Bearer $testToken'));

        if (request.method == 'POST' && request.url.path == '/api/workflows/1/sessions') {
          final body = jsonDecode(request.body) as Map<String, dynamic>;
          expect(body['client_id'], equals('sess-1'));
          return http.Response(jsonEncode({'id': 10, 'status': 'active'}), 201);
        }

        if (request.method == 'POST' && request.url.path == '/api/workout-sessions/10/logs') {
          final body = jsonDecode(request.body) as Map<String, dynamic>;
          expect(body['client_id'], equals('log-1'));
          expect(body['actual_load'], equals('100.0'));
          return http.Response(jsonEncode({'id': 100}), 201);
        }

        if (request.method == 'POST' && request.url.path == '/api/workout-sessions/10/complete') {
          return http.Response(jsonEncode({'id': 10, 'status': 'completed'}), 200);
        }

        return http.Response('Not Found: ${request.url}', 404);
      });

      final client = SyncHttpClient(
        client: mockClient,
        baseUrl: testBaseUrl,
        authToken: testToken,
      );

      final payload = SyncPushPayload(
        sessions: [
          WorkoutSession(
            clientId: 'sess-1',
            userId: 1,
            workflowId: 1,
            sectionId: 'day_1',
            sectionTitle: 'Day 1',
            status: 'completed',
            startedAt: DateTime.utc(2026, 10, 7, 10),
            completedAt: DateTime.utc(2026, 10, 7, 11),
          ),
        ],
        setLogs: [
          WorkoutSetLog(
            clientId: 'log-1',
            sessionClientId: 'sess-1',
            blockClientId: 'blk_1',
            nodeTypeSlug: 'exercise_squat',
            setIndex: 1,
            prescribedReps: '5',
            prescribedLoad: '100.0',
            actualReps: '5',
            actualLoad: '100.0',
            actualRpe: '8.0',
            completed: true,
            createdAt: DateTime.utc(2026, 10, 7, 10, 5),
          ),
        ],
      );

      final result = await client.pushMutations(payload);

      expect(calls, equals([
        'POST /api/workflows/1/sessions',
        'POST /api/workout-sessions/10/logs',
        'POST /api/workout-sessions/10/complete',
      ]));
      expect(result, isNotNull);
      expect(result!.items, hasLength(2));
      expect(result.items.every((i) => i.status == SyncItemStatus.accepted), isTrue);
    });

    test('pushMutations with empty payload returns null without triggering network call', () async {
      var networkCalled = false;
      final mockClient = MockClient((request) async {
        networkCalled = true;
        return http.Response('OK', 200);
      });

      final client = SyncHttpClient(
        client: mockClient,
        baseUrl: testBaseUrl,
        authToken: testToken,
      );

      final result = await client.pushMutations(const SyncPushPayload());

      expect(result, isNull);
      expect(networkCalled, isFalse);
    });

    test('pushMutations processes multiple offline sessions sequentially in Start->Logs->Complete order', () async {
      final calls = <String>[];
      var nextSessionServerId = 10;

      final mockClient = MockClient((request) async {
        calls.add('${request.method} ${request.url.path}');
        if (request.method == 'POST' && request.url.path == '/api/workflows/1/sessions') {
          final id = nextSessionServerId++;
          return http.Response(jsonEncode({'id': id, 'status': 'active'}), 201);
        }
        if (request.method == 'POST' && request.url.path.endsWith('/logs')) {
          return http.Response(jsonEncode({'id': 99}), 201);
        }
        if (request.method == 'POST' && request.url.path.endsWith('/complete')) {
          return http.Response(jsonEncode({'status': 'completed'}), 200);
        }
        return http.Response('Not found', 404);
      });

      final client = SyncHttpClient(
        client: mockClient,
        baseUrl: testBaseUrl,
        authToken: testToken,
      );

      final payload = SyncPushPayload(
        sessions: [
          WorkoutSession(
            clientId: 'sess-2',
            userId: 1,
            workflowId: 1,
            sectionId: 'day_2',
            sectionTitle: 'Day 2',
            status: 'completed',
            startedAt: DateTime.utc(2026, 10, 8, 10),
            completedAt: DateTime.utc(2026, 10, 8, 11),
          ),
          WorkoutSession(
            clientId: 'sess-1',
            userId: 1,
            workflowId: 1,
            sectionId: 'day_1',
            sectionTitle: 'Day 1',
            status: 'completed',
            startedAt: DateTime.utc(2026, 10, 7, 10),
            completedAt: DateTime.utc(2026, 10, 7, 11),
          ),
        ],
        setLogs: [
          WorkoutSetLog(
            clientId: 'log-d2',
            sessionClientId: 'sess-2',
            blockClientId: 'ex_2',
            nodeTypeSlug: 'exercise',
            setIndex: 1,
            actualReps: '8',
            actualLoad: '60.0',
            completed: true,
            createdAt: DateTime.utc(2026, 10, 8, 10, 5),
          ),
          WorkoutSetLog(
            clientId: 'log-d1',
            sessionClientId: 'sess-1',
            blockClientId: 'ex_1',
            nodeTypeSlug: 'exercise',
            setIndex: 1,
            actualReps: '5',
            actualLoad: '100.0',
            completed: true,
            createdAt: DateTime.utc(2026, 10, 7, 10, 5),
          ),
        ],
      );

      final result = await client.pushMutations(payload);
      expect(result, isNotNull);
      expect(calls, equals([
        'POST /api/workflows/1/sessions',
        'POST /api/workout-sessions/10/logs',
        'POST /api/workout-sessions/10/complete',
        'POST /api/workflows/1/sessions',
        'POST /api/workout-sessions/11/logs',
        'POST /api/workout-sessions/11/complete',
      ]));
    });
  });
}
