import 'dart:convert';
import 'package:drift/native.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:repengine_core/repengine_core.dart';
import 'package:repengine_mobile/core/database/app_database.dart';
import 'package:repengine_mobile/core/network/server_config.dart';
import 'package:repengine_mobile/features/sync/application/sync_engine.dart';
import 'package:repengine_mobile/features/sync/data/sync_http_client.dart';
import 'package:repengine_mobile/features/workout_execution/data/workout_repository.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  late AppDatabase db;
  late WorkoutRepository repository;
  late SharedPreferences prefs;

  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    prefs = await SharedPreferences.getInstance();
    db = AppDatabase.forTesting(NativeDatabase.memory());
    repository = WorkoutRepository(db);
  });

  tearDown(() async {
    await db.close();
  });

  test('Full Sync Cycle: pushes queued mutations, purges queue, and pulls workflows + Graph v2 state', () async {
    final session = await repository.startSession(
      clientId: 'sess-offline-1',
      workflowId: 10,
      sectionId: 'day_1',
      sectionTitle: 'Push Day',
      startedAt: DateTime.utc(2026, 10, 8, 9),
    );
    expect(session.clientId, equals('sess-offline-1'));

    final setLog = await repository.logSet(
      clientId: 'log-offline-1',
      sessionClientId: 'sess-offline-1',
      blockClientId: 'blk-bench',
      nodeTypeSlug: 'exercise_bench',
      setIndex: 1,
      prescribedReps: '5',
      prescribedLoad: '80.0',
      actualReps: '5',
      actualLoad: '80.0',
      actualRpe: '8.0',
      completed: true,
      createdAt: DateTime.utc(2026, 10, 8, 9, 5),
    );
    expect(setLog.clientId, equals('log-offline-1'));

    var queue = await db.select(db.syncQueueTable).get();
    expect(queue, hasLength(2));

    var pushSessionCalled = false;
    var pushSetCalled = false;
    var pullCalled = false;

    final mockClient = MockClient((request) async {
      if (request.url.path == '/workflows/10/sessions' && request.method == 'POST') {
        pushSessionCalled = true;
        return http.Response(jsonEncode({'id': 101, 'status': 'active'}), 201);
      }

      if (request.url.path == '/workout-sessions/101/set-logs' && request.method == 'POST') {
        pushSetCalled = true;
        return http.Response(jsonEncode({'id': 202}), 201);
      }

      if (request.url.path == '/workflows' && request.method == 'GET') {
        pullCalled = true;
        return http.Response(
          jsonEncode({
            'data': [
              {
                'id': 10,
                'user_id': 1,
                'name': 'Push Pull Legs - Push',
                'description': 'Hypertrophy cycle',
                'is_public': false,
                'created_at': '2026-10-01T10:00:00Z',
                'updated_at': '2026-10-08T09:30:00Z',
                'block_count': 4,
              }
            ],
          }),
          200,
        );
      }

      if (request.url.path == '/workflows/10' && request.method == 'GET') {
        return http.Response(
          jsonEncode({
            'id': 10,
            'user_id': 1,
            'name': 'Push Pull Legs - Push',
            'description': 'Hypertrophy cycle',
            'is_public': false,
            'created_at': '2026-10-01T10:00:00Z',
            'updated_at': '2026-10-08T09:30:00Z',
            'block_count': 4,
            'blocks': [
              {
                'id': 1,
                'workflow_id': 10,
                'node_type_slug': 'section',
                'position': 0,
                'data': {'title': 'Push Day', 'node_id': 'day_1'},
              }
            ],
          }),
          200,
        );
      }

      if (request.url.path == '/workflows/10/graph/state' && request.method == 'GET') {
        return http.Response(
          jsonEncode({
            'current_day_id': 'day_1',
            'cycle_count': 1,
            'week_count': 2,
          }),
          200,
        );
      }

      if (request.url.path == '/workflows/10/graph/resolve-day' && request.method == 'GET') {
        return http.Response(
          jsonEncode({
            'day_id': 'day_1',
            'day_name': 'Push Day',
            'items': [
              {
                'node_id': 'ex_bench',
                'type': 'exercise',
                'exercise_name': 'Bench Press',
                'exercise_slug': 'barbell_bench_press',
                'target_load': 82.5,
                'sets': 3,
                'target_reps': '5',
                'rest_seconds': 180,
              }
            ],
          }),
          200,
        );
      }

      if (request.url.path == '/workflows/10/progression-states' && request.method == 'GET') {
        return http.Response(jsonEncode([]), 200);
      }

      if (request.url.path == '/workflows/10/sessions' && request.method == 'GET') {
        return http.Response(jsonEncode({'data': []}), 200);
      }

      return http.Response('Not Found', 404);
    });

    final httpClient = SyncHttpClient(
      client: mockClient,
      baseUrl: 'http://localhost:8080',
    );

    final syncEngine = SyncEngine(
      httpClient: httpClient,
      repository: repository,
      db: db,
      prefs: prefs,
    );

    final success = await syncEngine.syncNow();
    expect(success, isTrue);
    expect(pushSessionCalled, isTrue);
    expect(pushSetCalled, isTrue);
    expect(pullCalled, isTrue);

    queue = await db.select(db.syncQueueTable).get();
    expect(queue, isEmpty);

    final sessionsInDb = await db.select(db.workoutSessionsTable).get();
    expect(sessionsInDb.first.serverId, equals(101));

    final routines = await db.select(db.routinesTable).get();
    expect(routines, hasLength(1));
    expect(routines.first.name, equals('Push Pull Legs - Push'));
    expect(routines.first.resolvedDaysJson, contains('barbell_bench_press'));
    expect(routines.first.graphStateJson, contains('"week_count":2'));

    expect(prefs.getString('repengine_last_synced_at'), isNotNull);
    expect(syncEngine.state.status, equals(SyncStatus.success));
  });

  test('SyncEngine gracefully handles push failure without data loss in outbox queue', () async {
    await repository.startSession(
      clientId: 'sess-retry-1',
      workflowId: 5,
      sectionId: 'sec-1',
      sectionTitle: 'Workout',
      startedAt: DateTime.utc(2026, 10, 8, 9),
    );

    final mockClient = MockClient((request) async {
      return http.Response('Internal Server Error', 500);
    });

    final httpClient = SyncHttpClient(
      client: mockClient,
      baseUrl: 'http://localhost:8080',
    );

    final syncEngine = SyncEngine(
      httpClient: httpClient,
      repository: repository,
      db: db,
      prefs: prefs,
    );

    final success = await syncEngine.syncNow();
    expect(success, isFalse);
    expect(syncEngine.state.status, equals(SyncStatus.error));

    final queue = await db.select(db.syncQueueTable).get();
    expect(queue, hasLength(1));
    expect(queue.first.entityClientId, equals('sess-retry-1'));
  });

  test('SyncEngine persists progression states received during pull phase', () async {
    final mockClient = MockClient((request) async {
      if (request.url.path == '/workflows' && request.method == 'GET') {
        return http.Response(
          jsonEncode({
            'data': [
              {
                'id': 20,
                'user_id': 1,
                'name': 'OHP Focus',
                'description': '',
                'is_public': false,
                'created_at': '2026-10-08T09:00:00Z',
                'updated_at': '2026-10-08T09:00:00Z',
                'block_count': 0,
              }
            ],
          }),
          200,
        );
      }
      if (request.url.path == '/workflows/20' && request.method == 'GET') {
        return http.Response(
          jsonEncode({
            'id': 20,
            'user_id': 1,
            'name': 'OHP Focus',
            'description': '',
            'is_public': false,
            'created_at': '2026-10-08T09:00:00Z',
            'updated_at': '2026-10-08T09:00:00Z',
            'block_count': 0,
            'blocks': [],
          }),
          200,
        );
      }
      if (request.url.path == '/workflows/20/progression-states') {
        return http.Response(
          jsonEncode([
            {
              'id': 101,
              'user_id': 1,
              'workflow_id': 20,
              'block_key': 'blk-ohp',
              'node_type_slug': 'exercise_overhead_press',
              'state_type': 'linear',
              'outcome': 'progressed',
              'suggested_load': '62.5',
              'current_week': 3,
              'suggested_week': 4,
              'summary': 'Week 4 Target: +2.5 kg',
              'updated_at': '2026-10-08T10:00:00Z',
            }
          ]),
          200,
        );
      }
      if (request.url.path == '/workflows/20/sessions') {
        return http.Response(jsonEncode({'data': []}), 200);
      }
      return http.Response('Not Found', 404);
    });

    final httpClient = SyncHttpClient(
      client: mockClient,
      baseUrl: 'http://localhost:8080',
    );

    final syncEngine = SyncEngine(
      httpClient: httpClient,
      repository: repository,
      db: db,
      prefs: prefs,
    );

    final success = await syncEngine.syncNow();
    expect(success, isTrue);

    final states = await db.select(db.progressionStatesTable).get();
    expect(states, hasLength(1));
    expect(states.first.blockKey, equals('blk-ohp'));
    expect(states.first.suggestedLoad, equals('62.5'));
    expect(states.first.summary, equals('Week 4 Target: +2.5 kg'));
  });

  test('handleHealthChange auto-syncs when online and respects simulateOffline', () async {
    var syncTriggered = false;

    final mockClient = MockClient((request) async {
      if (request.url.path == '/workflows') {
        syncTriggered = true;
        return http.Response(jsonEncode({'data': []}), 200);
      }
      return http.Response('Not Found', 404);
    });

    final httpClient = SyncHttpClient(
      client: mockClient,
      baseUrl: 'http://localhost:8080',
    );

    final syncEngine = SyncEngine(
      httpClient: httpClient,
      repository: repository,
      db: db,
      prefs: prefs,
    );

    final nowTime = DateTime.utc(2026, 10, 8, 10);
    final onlineHealth = ServerConnectionState(
      state: ConnectionStateEnum.online,
      latencyMs: 15,
      lastCheckedAt: nowTime,
      errorMessage: null,
    );

    syncEngine.handleHealthChange(onlineHealth, true);
    expect(syncTriggered, isFalse);

    final offlineHealth = ServerConnectionState(
      state: ConnectionStateEnum.offline,
      latencyMs: null,
      lastCheckedAt: nowTime,
      errorMessage: 'offline',
    );
    syncEngine.handleHealthChange(offlineHealth, false);
    expect(syncTriggered, isFalse);

    syncEngine.handleHealthChange(onlineHealth, false);
    await pumpEventQueue();
    expect(syncTriggered, isTrue);
  });

  test('reconciles deleted workflows on pull and removes stale local routines', () async {
    await repository.upsertWorkflows([
      Workflow(
        id: 2,
        userId: 1,
        name: 'GZCLP Hybrid 4-Day',
        description: 'Old routine',
        createdAt: DateTime.utc(2026, 10, 8, 8),
        updatedAt: DateTime.utc(2026, 10, 8, 8),
      ),
    ]);

    final mockClient = MockClient((request) async {
      if (request.url.path == '/workflows') {
        return http.Response(
          jsonEncode({
            'data': [
              {
                'id': 3,
                'user_id': 1,
                'name': '4-Day PHUL Calisthenics Split',
                'description': 'New cloned routine',
                'is_public': false,
                'created_at': '2026-10-08T11:00:00Z',
                'updated_at': '2026-10-08T11:00:00Z',
                'block_count': 34,
              }
            ],
          }),
          200,
        );
      }
      if (request.url.path == '/workflows/3') {
        return http.Response(
          jsonEncode({
            'id': 3,
            'user_id': 1,
            'name': '4-Day PHUL Calisthenics Split',
            'description': 'New cloned routine',
            'is_public': false,
            'created_at': '2026-10-08T11:00:00Z',
            'updated_at': '2026-10-08T11:00:00Z',
            'block_count': 34,
            'blocks': [],
          }),
          200,
        );
      }
      if (request.url.path == '/workflows/3/progression-states') {
        return http.Response(jsonEncode([]), 200);
      }
      if (request.url.path == '/workflows/3/sessions') {
        return http.Response(jsonEncode({'data': []}), 200);
      }
      return http.Response('Not Found', 404);
    });

    final httpClient = SyncHttpClient(
      client: mockClient,
      baseUrl: 'http://localhost:8080',
    );

    final syncEngine = SyncEngine(
      httpClient: httpClient,
      repository: repository,
      db: db,
      prefs: prefs,
    );

    final success = await syncEngine.syncNow(forceFullSync: true);
    expect(success, isTrue);

    final routines = await db.select(db.routinesTable).get();
    expect(routines, hasLength(1));
    expect(routines.first.id, equals(3));
    expect(routines.first.name, equals('4-Day PHUL Calisthenics Split'));
  });
}
