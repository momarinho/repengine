import assert from 'node:assert/strict';
import test from 'node:test';
import { applyGraphHydration, extractDayIDsFromRoutine } from './graphHydration.ts';
import type { PlayerRoutine } from './types.ts';
import type { ProgressionState } from '../progression-states/types.ts';

function sampleRoutine(): PlayerRoutine {
	return {
		id: 4,
		name: 'Home Gym',
		description: '',
		focus: 'Workout session',
		totalMinutes: 60,
		elapsedSeconds: 0,
		totalVolume: 'Not tracked',
		averageIntensity: 'Not tracked',
		peakHeartRate: 'Not tracked',
		initialBlockIndex: 0,
		sections: [
			{ id: '10', title: 'Day 1', subtitle: '', kind: 'day', startBlockIndex: 0, blockCount: 3 }
		],
		blocks: [
			{
				id: '10',
				workflowBlockID: 10,
				node_type_slug: 'section',
				title: 'Day 1',
				subtitle: '',
				data: { node_id: 'node_day_1', kind: 'day', title: 'Day 1' }
			},
			{
				id: '11',
				workflowBlockID: 11,
				node_type_slug: 'superset',
				title: 'Ring Push-Up + Deadlift',
				subtitle: '',
				sets: 3,
				data: {
					node_id: 'd1_super_1',
					exercise_a_name: 'Ring Push-Up (Controlled Depth)',
					exercise_b_name: 'Deadlift',
					start_load_a: 0,
					start_load_b: 45,
					reps_a: '5-8',
					reps_b: '3-5',
					load_unit_a: 'kg',
					load_unit_b: 'kg'
				}
			},
			{
				id: '12',
				workflowBlockID: 12,
				node_type_slug: 'exercise',
				title: 'Barbell Squat',
				subtitle: '',
				sets: 5,
				reps: '3+',
				load: 60,
				loadUnit: 'kg',
				data: {
					node_id: 'node_ex_squat',
					exercise_name: 'Barbell Squat'
				}
			}
		]
	};
}

test('extractDayIDsFromRoutine extracts node_id for day sections', () => {
	const routine = sampleRoutine();
	assert.deepEqual(extractDayIDsFromRoutine(routine), ['node_day_1']);
});

test('applyGraphHydration updates superset A/B loads and exercise stage from Graph Engine', () => {
	const routine = sampleRoutine();
	const legacyStates: ProgressionState[] = [];

	const res = applyGraphHydration(
		routine,
		legacyStates,
		[
			{
				day_id: 'day_1',
				day_name: 'Day 1',
				items: [
					{
						node_id: 'd1_super_1',
						type: 'superset',
						exercise_a_name: 'Ring Push-Up (Controlled Depth)',
						exercise_b_name: 'Deadlift',
						target_load_a: 12.5,
						target_load_b: 50,
						reps_a: '5-8',
						reps_b: '3-5'
					},
					{
						node_id: 'node_ex_squat',
						type: 'exercise',
						exercise_name: 'Barbell Squat',
						target_load: 60,
						sets: 6,
						target_reps: '2+'
					}
				]
			}
		],
		{
			current_day_id: 'day_1',
			week_count: 2,
			exercise_states: {
				'Ring Push-Up (Controlled Depth)': { load: 12.5, consecutive_successes: 1 },
				Deadlift: { load: 50, consecutive_successes: 1 },
				'Barbell Squat': { load: 60, stage: '6x2+', sets: 6, reps: '2+', consecutive_failures: 1 }
			}
		}
	);

	assert.ok(res.routine);
	const sup = res.routine.blocks[1];
	assert.equal(sup.data?.start_load_a, 12.5);
	assert.equal(sup.data?.start_load_b, 50);

	const supProg = res.progressionStates.find((s) => s.workflow_block_id === 11);
	assert.ok(supProg);
	assert.equal(supProg.metadata.suggested_load_a, '12.5 kg');
	assert.equal(supProg.metadata.suggested_load_b, '50 kg');
	assert.equal(supProg.suggested_load, '12.5 kg / 50 kg');

	const sq = res.routine.blocks[2];
	assert.equal(sq.sets, 6);
	assert.equal(sq.reps, '2+');

	const sqProg = res.progressionStates.find((s) => s.workflow_block_id === 12);
	assert.ok(sqProg);
	assert.equal(sqProg.metadata.sets_planned, 6);
	assert.equal(sqProg.metadata.reps_planned, '2+');
	assert.equal(sqProg.metadata.stage, '6x2+');
});
