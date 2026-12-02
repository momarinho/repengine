import { findCatalogExerciseByNameOrAlias } from './exercises';

export interface ExerciseDemoFrame {
	label: string;
	src: string;
}

export interface ExerciseDemo {
	repdbId: string;
	repdbName: string;
	primaryMuscles: string[];
	secondaryMuscles: string[];
	difficulty?: string;
	images: ExerciseDemoFrame[];
	instructions: string[];
	tips: string[];
}

export interface ResolvedExerciseDemo {
	slug: string;
	displayName: string;
	demo: ExerciseDemo | null;
	youtubeSearchUrl: string;
}

export const EXERCISE_DEMO_BY_SLUG: Record<string, ExerciseDemo> = {
	"barbell_squat": {
		"repdbId": "squat",
		"repdbName": "Barbell Back Squat",
		"primaryMuscles": [
			"gluteus_maximus",
			"quadriceps"
		],
		"secondaryMuscles": [
			"erector_spinae",
			"hamstrings"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/squat-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/squat-peak.webp"
			}
		],
		"instructions": [
			"Position the bar on your upper traps.",
			"Unrack and step back, feet shoulder-width apart.",
			"Brace your core and squat down until thighs are parallel.",
			"Drive through your heels to stand back up.",
			"Repeat."
		],
		"tips": [
			"Keep your chest up throughout the movement.",
			"Push your knees out in line with your toes."
		]
	},
	"barbell_front_squat": {
		"repdbId": "front-squat",
		"repdbName": "Front Squat",
		"primaryMuscles": [
			"gluteus_maximus",
			"quadriceps"
		],
		"secondaryMuscles": [
			"erector_spinae",
			"hamstrings"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/front-squat-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/front-squat-peak.webp"
			}
		],
		"instructions": [
			"Clean or rack the bar to your front deltoids with elbows high.",
			"Squat down keeping torso upright until thighs are parallel.",
			"Drive back up.",
			"Repeat."
		],
		"tips": [
			"Maintain high elbows to keep the bar stable.",
			"A more upright torso increases quad activation."
		]
	},
	"barbell_deadlift": {
		"repdbId": "deadlift",
		"repdbName": "Barbell Deadlift",
		"primaryMuscles": [
			"erector_spinae",
			"gluteus_maximus",
			"hamstrings"
		],
		"secondaryMuscles": [
			"quadriceps",
			"trapezius"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/deadlift-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/deadlift-peak.webp"
			}
		],
		"instructions": [
			"Stand with feet hip-width apart, bar over mid-foot.",
			"Hinge at the hips and grip the bar.",
			"Brace your core and lift by extending hips and knees.",
			"Stand tall at the top, then lower under control.",
			"Repeat."
		],
		"tips": [
			"Keep the bar close to your body.",
			"Do not round your lower back."
		]
	},
	"barbell_romanian_deadlift": {
		"repdbId": "romanian-deadlift",
		"repdbName": "Romanian Deadlift",
		"primaryMuscles": [
			"gluteus_maximus",
			"hamstrings"
		],
		"secondaryMuscles": [
			"erector_spinae"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/romanian-deadlift-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/romanian-deadlift-peak.webp"
			}
		],
		"instructions": [
			"Stand holding a barbell at hip level with an overhand grip.",
			"Hinge at the hips, pushing them back while keeping legs nearly straight.",
			"Lower the bar along your legs until you feel a hamstring stretch.",
			"Drive your hips forward to return to standing.",
			"Repeat."
		],
		"tips": [
			"Keep your spine neutral and avoid rounding the lower back.",
			"Maintain the same slight knee bend for the entire rep.",
			"Go only as deep as your hamstring flexibility allows."
		]
	},
	"dumbbell_romanian_deadlift": {
		"repdbId": "dumbbell-romanian-deadlift",
		"repdbName": "Dumbbell Romanian Deadlift",
		"primaryMuscles": [
			"gluteus_maximus",
			"hamstrings"
		],
		"secondaryMuscles": [
			"erector_spinae",
			"forearm_flexors"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/dumbbell-romanian-deadlift-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/dumbbell-romanian-deadlift-peak.webp"
			}
		],
		"instructions": [
			"Stand holding dumbbells in front of your thighs with a soft knee bend.",
			"Hinge at the hips and push your glutes back.",
			"Lower the dumbbells along your legs until you feel a hamstring stretch.",
			"Keep your back flat and shoulders pulled back.",
			"Drive your hips forward to return to standing.",
			"Repeat for the desired number of reps."
		],
		"tips": [
			"Keep your knee angle constant; the movement is a hinge, not a squat.",
			"Tuck your chin slightly to keep your spine in one straight line.",
			"Squeeze your glutes at the top without leaning backward."
		]
	},
	"single_leg_rdl": {
		"repdbId": "one-arm-single-leg-dumbbell-romanian-deadlift",
		"repdbName": "One-Arm Single-Leg Dumbbell Romanian Deadlift",
		"primaryMuscles": [
			"gluteus_maximus",
			"hamstrings"
		],
		"secondaryMuscles": [
			"erector_spinae",
			"forearm_flexors",
			"gluteus_medius",
			"obliques"
		],
		"difficulty": "advanced",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/one-arm-single-leg-dumbbell-romanian-deadlift-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/one-arm-single-leg-dumbbell-romanian-deadlift-peak.webp"
			}
		],
		"instructions": [
			"Stand on one leg holding a dumbbell in the opposite hand.",
			"Free arm out to the side for balance, free leg hovering just off the floor.",
			"Hinge at the standing hip, pushing it back while the free leg extends behind to counterbalance.",
			"Keep the hips square to the floor — do not open them to the side.",
			"Lower the dumbbell toward the foot of the standing leg, feeling a deep hamstring stretch.",
			"Drive the hip forward to return to standing under control.",
			"Complete all reps on one side, then switch."
		],
		"tips": [
			"Start lighter than you think — balance and anti-rotation demands are the limit, not hamstring strength.",
			"If you rotate open, pause and reset; a shorter clean ROM beats a full ROM with rotation.",
			"Eyes on a fixed spot on the floor a few feet in front helps balance."
		]
	},
	"barbell_hip_thrust": {
		"repdbId": "hip-thrust",
		"repdbName": "Barbell Hip Thrust",
		"primaryMuscles": [
			"gluteus_maximus",
			"gluteus_medius"
		],
		"secondaryMuscles": [
			"hamstrings"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/hip-thrust-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/hip-thrust-peak.webp"
			}
		],
		"instructions": [
			"Sit on the floor with your upper back against a bench, barbell across your hips.",
			"Drive your hips up until your thighs are parallel to the floor.",
			"Squeeze your glutes at the top.",
			"Lower your hips back down with control.",
			"Repeat."
		],
		"tips": [
			"Tuck your chin and keep your ribs down at the top.",
			"Finish with your shins vertical, driving through your heels.",
			"Reach full hip extension without arching your lower back."
		]
	},
	"machine_hip_thrust": {
		"repdbId": "smith-machine-hip-thrust",
		"repdbName": "Smith Machine Hip Thrust",
		"primaryMuscles": [
			"gluteus_maximus",
			"gluteus_medius"
		],
		"secondaryMuscles": [
			"hamstrings"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/smith-machine-hip-thrust-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/smith-machine-hip-thrust-peak.webp"
			}
		],
		"instructions": [
			"Set a flat bench inside the Smith machine, parallel to the bar and positioned so the bar will sit over your hip crease.",
			"Set the bar low enough that you can get under it while seated on the floor, then sit with your upper back against the bench.",
			"Slide your hips under the bar so it sits over your hip crease, pad it if you need to, and unhook it with your feet flat and about hip-width apart.",
			"Drive through your heels and extend your hips until your thighs and torso form a straight line, squeezing the glutes at the top.",
			"Lower your hips under control until they are just off the floor, and repeat for the desired number of repetitions."
		],
		"tips": [
			"Line the bench up before you load the bar. The bar can only move straight up and down, so if the bench is out of place the bar lands on your stomach or your thighs and there is no adjusting mid-set.",
			"Set the safety stops where the bar sits at the bottom of your range. Getting out from under a loaded Smith bar on the floor is awkward, and the stops make it a non-event.",
			"Look at a point in front of you rather than at the ceiling. Keeping the chin tucked stops the movement turning into a lower-back arch at lockout."
		]
	},
	"barbell_lunge": {
		"repdbId": "barbell-lunge",
		"repdbName": "Barbell Lunge",
		"primaryMuscles": [
			"gluteus_maximus",
			"quadriceps"
		],
		"secondaryMuscles": [
			"erector_spinae",
			"gluteus_medius",
			"hamstrings"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/barbell-lunge-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/barbell-lunge-peak.webp"
			}
		],
		"instructions": [
			"Place a barbell across your upper back and stand tall.",
			"Step forward with one leg into a long stride.",
			"Lower your back knee toward the ground until your front thigh is parallel.",
			"Drive through your front heel to return to standing.",
			"Complete reps on one side, then switch."
		],
		"tips": [
			"Take a stride long enough that your front knee stays over your ankle.",
			"Keep your torso upright and core braced under the bar.",
			"Push the floor away through the front heel, not the toes."
		]
	},
	"bulgarian_split_squat": {
		"repdbId": "bulgarian-split-squat",
		"repdbName": "Bulgarian Split Squat",
		"primaryMuscles": [
			"gluteus_maximus",
			"quadriceps"
		],
		"secondaryMuscles": [
			"hamstrings"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/bulgarian-split-squat-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/bulgarian-split-squat-peak.webp"
			}
		],
		"instructions": [
			"Stand in front of a bench, place one foot behind you on the bench.",
			"Hold dumbbells at your sides.",
			"Lower your body until your front thigh is parallel to the floor.",
			"Push through your front heel to stand back up.",
			"Repeat on both sides."
		],
		"tips": [
			"Keep most of your weight on the front leg.",
			"Track your front knee over your toes without letting it cave inward.",
			"Square your hips forward and avoid rotating toward the bench."
		]
	},
	"smith_machine_squat": {
		"repdbId": "smith-machine-squat",
		"repdbName": "Smith Machine Squat",
		"primaryMuscles": [
			"gluteus_maximus",
			"quadriceps"
		],
		"secondaryMuscles": [
			"erector_spinae",
			"gluteus_medius",
			"hamstrings"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/smith-machine-squat-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/smith-machine-squat-peak.webp"
			}
		],
		"instructions": [
			"Set the Smith machine bar at shoulder height and step under it.",
			"Position the bar across your upper traps and unrack it.",
			"Stand with feet shoulder-width apart, slightly forward of the bar.",
			"Descend until your thighs are parallel to the floor.",
			"Drive through your heels to return to standing.",
			"Repeat for the desired number of reps."
		],
		"tips": [
			"Keep your knees tracking in line with your toes.",
			"Brace your core and keep your chest up throughout the movement.",
			"Set the safety stops just below your lowest squat depth."
		]
	},
	"leg_press": {
		"repdbId": "leg-press",
		"repdbName": "Leg Press",
		"primaryMuscles": [
			"gluteus_maximus",
			"quadriceps"
		],
		"secondaryMuscles": [
			"hamstrings"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/leg-press-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/leg-press-peak.webp"
			}
		],
		"instructions": [
			"Sit in the leg press machine with feet shoulder-width apart on the platform.",
			"Release the safety catches and lower the platform by bending your knees.",
			"Push the platform back up until legs are nearly straight.",
			"Do not lock your knees at the top.",
			"Repeat."
		],
		"tips": [
			"Keep your lower back and hips pressed into the seat.",
			"Lower only as far as you can without your hips tucking under.",
			"Drive evenly through your whole foot, not just your toes."
		]
	},
	"leg_extension": {
		"repdbId": "leg-extension",
		"repdbName": "Leg Extension",
		"primaryMuscles": [
			"quadriceps"
		],
		"secondaryMuscles": [],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/leg-extension-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/leg-extension-peak.webp"
			}
		],
		"instructions": [
			"Sit in the leg extension machine with ankles behind the pad.",
			"Extend your legs until they are straight.",
			"Squeeze your quads at the top.",
			"Lower with control.",
			"Repeat."
		],
		"tips": [
			"Adjust the seat so your knees align with the machine's pivot point.",
			"Keep your back pressed against the pad throughout.",
			"Avoid swinging the weight up with momentum."
		]
	},
	"leg_curl": {
		"repdbId": "leg-curl",
		"repdbName": "Lying Leg Curl",
		"primaryMuscles": [
			"hamstrings"
		],
		"secondaryMuscles": [
			"gastrocnemius"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/leg-curl-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/leg-curl-peak.webp"
			}
		],
		"instructions": [
			"Lie face down on the leg curl machine with ankles under the pad.",
			"Curl your heels toward your glutes.",
			"Squeeze your hamstrings at the top.",
			"Lower with control.",
			"Repeat."
		],
		"tips": [
			"Keep your hips pressed into the bench throughout the set.",
			"Avoid jerking the weight up with your lower back.",
			"Use a full range of motion without letting the stack slam down."
		]
	},
	"seated_leg_curl": {
		"repdbId": "seated-leg-curl",
		"repdbName": "Seated Leg Curl",
		"primaryMuscles": [
			"hamstrings"
		],
		"secondaryMuscles": [
			"gastrocnemius"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/seated-leg-curl-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/seated-leg-curl-peak.webp"
			}
		],
		"instructions": [
			"Adjust the seat back and ankle pad so your knees align with the machine's pivot point.",
			"Sit upright, place the backs of your ankles on top of the pad, and grip the handles.",
			"Curl your lower legs down and back under the seat as far as the machine allows.",
			"Pause at peak contraction, then return the weight slowly to the starting position.",
			"Repeat for the desired reps."
		],
		"tips": [
			"Keep your back firmly against the backrest throughout the movement.",
			"Point toes slightly toward your shins at peak contraction to increase hamstring activation.",
			"Control the eccentric phase — do not let the weight pull your legs back quickly."
		]
	},
	"hip_abduction": {
		"repdbId": "hip-abduction",
		"repdbName": "Machine Hip Abduction",
		"primaryMuscles": [
			"gluteus_medius"
		],
		"secondaryMuscles": [
			"abductors"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/hip-abduction-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/hip-abduction-peak.webp"
			}
		],
		"instructions": [
			"Sit in the hip abduction machine with pads against your outer thighs.",
			"Push your legs apart against the resistance.",
			"Hold briefly at the widest point.",
			"Return to the starting position with control.",
			"Repeat."
		],
		"tips": [
			"Sit tall and keep your back against the pad.",
			"Don't let the weight stack slam down between reps.",
			"Choose a resistance that allows a full range of motion."
		]
	},
	"standing_calf_raise": {
		"repdbId": "standing-calf-raise",
		"repdbName": "Standing Calf Raise",
		"primaryMuscles": [
			"gastrocnemius"
		],
		"secondaryMuscles": [
			"soleus"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/standing-calf-raise-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/standing-calf-raise-peak.webp"
			}
		],
		"instructions": [
			"Stand on the edge of a platform or calf raise machine.",
			"Lower heels below the platform.",
			"Push up onto your toes.",
			"Lower slowly.",
			"Repeat."
		],
		"tips": [
			"Pause at the top to maximize contraction.",
			"Full heel drop increases range of motion."
		]
	},
	"seated_calf_raise": {
		"repdbId": "seated-calf-raise",
		"repdbName": "Seated Calf Raise",
		"primaryMuscles": [
			"soleus"
		],
		"secondaryMuscles": [
			"gastrocnemius"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/seated-calf-raise-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/seated-calf-raise-peak.webp"
			}
		],
		"instructions": [
			"Sit at a calf raise machine with the pads resting on your thighs.",
			"Lower your heels as far as possible.",
			"Raise up onto your toes.",
			"Lower under control.",
			"Repeat."
		],
		"tips": [
			"The bent knee slackens the gastrocnemius, so the soleus does more of the work.",
			"Use a full range of motion."
		]
	},
	"barbell_bench_press": {
		"repdbId": "bench-press",
		"repdbName": "Barbell Bench Press",
		"primaryMuscles": [
			"pectoralis_major"
		],
		"secondaryMuscles": [
			"anterior_deltoid",
			"triceps_brachii"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/bench-press-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/bench-press-peak.webp"
			}
		],
		"instructions": [
			"Lie flat on a bench with your eyes under the bar.",
			"Grip the bar slightly wider than shoulder-width.",
			"Unrack the bar and lower it to your mid-chest.",
			"Press the bar back up to full arm extension.",
			"Repeat for the desired number of reps."
		],
		"tips": [
			"Keep your feet flat on the floor.",
			"Maintain a slight arch in your lower back.",
			"Drive through your legs for stability."
		]
	},
	"barbell_floor_press": {
		"repdbId": "floor-press",
		"repdbName": "Floor Press",
		"primaryMuscles": [
			"pectoralis_major"
		],
		"secondaryMuscles": [
			"anterior_deltoid",
			"triceps_brachii"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/floor-press-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/floor-press-peak.webp"
			}
		],
		"instructions": [
			"Lie on the floor and position yourself under a barbell in a rack.",
			"Unrack the bar and lower it to your chest until your upper arms touch the floor.",
			"Press back up to lockout.",
			"Repeat."
		],
		"tips": [
			"Elbows touching the floor provides a natural stopping point.",
			"Useful for addressing lockout weakness."
		]
	},
	"barbell_incline_bench_press": {
		"repdbId": "incline-bench-press",
		"repdbName": "Incline Barbell Bench Press",
		"primaryMuscles": [
			"pectoralis_major"
		],
		"secondaryMuscles": [
			"anterior_deltoid",
			"triceps_brachii"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/incline-bench-press-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/incline-bench-press-peak.webp"
			}
		],
		"instructions": [
			"Lie on an incline bench set to 30-45 degrees.",
			"Grip the bar slightly wider than shoulder-width and unrack.",
			"Lower the bar to your upper chest.",
			"Press the bar back up to full extension.",
			"Repeat."
		],
		"tips": [
			"Keep your shoulder blades pinched together against the bench.",
			"Lower the bar without bouncing it off your chest.",
			"Keep your feet planted and your glutes on the bench."
		]
	},
	"barbell_overhead_press": {
		"repdbId": "ohp",
		"repdbName": "Barbell Overhead Press",
		"primaryMuscles": [
			"anterior_deltoid",
			"lateral_deltoid"
		],
		"secondaryMuscles": [
			"trapezius",
			"triceps_brachii"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/ohp-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/ohp-peak.webp"
			}
		],
		"instructions": [
			"Stand with feet shoulder-width apart, bar at collarbone level.",
			"Brace your core and press the bar overhead.",
			"Lock out at the top with the bar over your mid-foot.",
			"Lower the bar back to collarbone height.",
			"Repeat."
		],
		"tips": [
			"Do not lean back excessively.",
			"Squeeze your glutes for stability."
		]
	},
	"barbell_bent_over_row": {
		"repdbId": "barbell-row",
		"repdbName": "Bent-Over Barbell Row",
		"primaryMuscles": [
			"latissimus_dorsi",
			"rhomboids"
		],
		"secondaryMuscles": [
			"biceps_brachii",
			"posterior_deltoid"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/barbell-row-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/barbell-row-peak.webp"
			}
		],
		"instructions": [
			"Hinge at the hips with a slight knee bend.",
			"Grip the bar slightly wider than shoulder-width.",
			"Pull the bar to your lower chest, squeezing your shoulder blades.",
			"Lower the bar under control.",
			"Repeat."
		],
		"tips": [
			"Keep your torso at roughly 45 degrees.",
			"Do not use momentum to swing the weight."
		]
	},
	"pendlay_row": {
		"repdbId": "pendlay-row",
		"repdbName": "Pendlay Row",
		"primaryMuscles": [
			"latissimus_dorsi",
			"rhomboids",
			"trapezius"
		],
		"secondaryMuscles": [
			"biceps_brachii",
			"erector_spinae",
			"posterior_deltoid"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/pendlay-row-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/pendlay-row-peak.webp"
			}
		],
		"instructions": [
			"Load a barbell and set it on the floor.",
			"Hinge at the hips until your torso is parallel to the ground, knees slightly bent.",
			"Grip the bar slightly wider than shoulder-width with an overhand grip.",
			"Explosively pull the bar to your lower chest.",
			"Lower the bar back to the floor under control and pause before the next rep.",
			"Repeat."
		],
		"tips": [
			"Dead-stop each rep on the floor — no touch-and-go.",
			"Keep your torso locked at roughly 90 degrees; do not use body english.",
			"Drive the elbows up and back, not out to the sides."
		]
	},
	"close_grip_bench_press": {
		"repdbId": "close-grip-bench-press",
		"repdbName": "Close-Grip Bench Press",
		"primaryMuscles": [
			"triceps_brachii"
		],
		"secondaryMuscles": [
			"anterior_deltoid",
			"pectoralis_major"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/close-grip-bench-press-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/close-grip-bench-press-peak.webp"
			}
		],
		"instructions": [
			"Lie on a flat bench and grip the barbell with hands shoulder-width apart.",
			"Lower the bar to your lower chest keeping elbows close to your sides.",
			"Press back up to full extension.",
			"Repeat."
		],
		"tips": [
			"Keep elbows tucked to maximize triceps activation.",
			"Avoid too-narrow a grip to prevent wrist strain."
		]
	},
	"ring_push_up": {
		"repdbId": "ring-push-up",
		"repdbName": "Ring Push-Up",
		"primaryMuscles": [
			"pectoralis_major",
			"triceps_brachii"
		],
		"secondaryMuscles": [
			"anterior_deltoid",
			"serratus_anterior"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/ring-push-up-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/ring-push-up-peak.webp"
			}
		],
		"instructions": [
			"Set the rings just above floor height.",
			"Grip the rings and assume a plank position with arms straight.",
			"Lower the chest toward the rings, keeping the elbows close to the body.",
			"Press back up to full arm extension.",
			"Repeat for the prescribed reps."
		],
		"tips": [
			"Keep the rings turned out at the top to engage the chest.",
			"Brace the core — the rings will magnify any wobble.",
			"Drop to knees to scale the difficulty."
		]
	},
	"push_up": {
		"repdbId": "push-up",
		"repdbName": "Push-Up",
		"primaryMuscles": [
			"pectoralis_major",
			"triceps_brachii"
		],
		"secondaryMuscles": [
			"anterior_deltoid"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/push-up-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/push-up-peak.webp"
			}
		],
		"instructions": [
			"Start in a high plank position with hands shoulder-width apart.",
			"Lower your body until your chest nearly touches the floor.",
			"Push back up to the starting position.",
			"Keep your body in a straight line throughout.",
			"Repeat."
		],
		"tips": [
			"Tuck your elbows toward your body rather than flaring them out wide.",
			"Brace your core and squeeze your glutes to prevent sagging hips.",
			"Keep your neck neutral by gazing slightly ahead of your hands."
		]
	},
	"pull_up": {
		"repdbId": "pull-up",
		"repdbName": "Pull-Up",
		"primaryMuscles": [
			"latissimus_dorsi"
		],
		"secondaryMuscles": [
			"biceps_brachii",
			"posterior_deltoid",
			"rhomboids"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/pull-up-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/pull-up-peak.webp"
			}
		],
		"instructions": [
			"Hang from a bar with an overhand grip, slightly wider than shoulder-width.",
			"Pull yourself up until your chin is over the bar.",
			"Lower yourself under control to a dead hang.",
			"Repeat."
		],
		"tips": [
			"Avoid swinging or kipping.",
			"Engage your lats by pulling your elbows down."
		]
	},
	"chin_up": {
		"repdbId": "chin-ups",
		"repdbName": "Chin-Ups",
		"primaryMuscles": [
			"biceps_brachii",
			"latissimus_dorsi"
		],
		"secondaryMuscles": [
			"rhomboids"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/chin-ups-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/chin-ups-peak.webp"
			}
		],
		"instructions": [
			"Hang from a bar with a shoulder-width underhand grip.",
			"Pull yourself up until chin is above the bar.",
			"Lower under control.",
			"Repeat."
		],
		"tips": [
			"Keep the core tight throughout.",
			"Avoid excessive swinging."
		]
	},
	"inverted_row": {
		"repdbId": "inverted-row",
		"repdbName": "Inverted Row",
		"primaryMuscles": [
			"latissimus_dorsi",
			"rhomboids",
			"trapezius"
		],
		"secondaryMuscles": [
			"biceps_brachii",
			"posterior_deltoid",
			"rectus_abdominis"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/inverted-row-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/inverted-row-peak.webp"
			}
		],
		"instructions": [
			"Set a barbell in a rack at about waist height.",
			"Lie underneath and grip the bar slightly wider than shoulder-width with an overhand grip.",
			"Hang with arms extended, heels on the floor, body straight from head to ankles.",
			"Pull your chest to the bar, squeezing the shoulder blades together.",
			"Lower yourself under control until arms are fully extended.",
			"Repeat."
		],
		"tips": [
			"Keep the core braced — no hip sag.",
			"To make it harder, elevate your feet; to make it easier, walk your feet in toward the bar.",
			"Pause briefly at the top with the chest against the bar."
		]
	},
	"ring_dips": {
		"repdbId": "ring-dips",
		"repdbName": "Ring Dips",
		"primaryMuscles": [
			"pectoralis_major",
			"triceps_brachii"
		],
		"secondaryMuscles": [
			"anterior_deltoid"
		],
		"difficulty": "advanced",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/ring-dips-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/ring-dips-peak.webp"
			}
		],
		"instructions": [
			"Support yourself on the rings with arms locked out.",
			"Lower your body by bending the elbows until upper arms are parallel to the ground.",
			"Press back up to the starting position.",
			"Repeat."
		],
		"tips": [
			"Keep the rings close to your body.",
			"Turn the rings out at the top for additional chest activation."
		]
	},
	"parallel_bar_dips": {
		"repdbId": "dips",
		"repdbName": "Chest Dips",
		"primaryMuscles": [
			"pectoralis_major",
			"triceps_brachii"
		],
		"secondaryMuscles": [
			"anterior_deltoid"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/dips-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/dips-peak.webp"
			}
		],
		"instructions": [
			"Grip parallel dip bars and lift yourself to the top position with arms locked.",
			"Lean your torso forward slightly.",
			"Lower your body by bending your elbows until shoulders are below elbows.",
			"Press back up to the starting position.",
			"Repeat."
		],
		"tips": [
			"Keep your shoulders pulled down away from your ears.",
			"Bend your knees and cross your ankles to minimize swinging.",
			"Stop the descent if you feel pinching in your shoulders."
		]
	},
	"pike_push_up": {
		"repdbId": "pike-push-ups",
		"repdbName": "Pike Push Ups",
		"primaryMuscles": [
			"anterior_deltoid",
			"lateral_deltoid"
		],
		"secondaryMuscles": [
			"trapezius",
			"triceps_brachii"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/pike-push-ups-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/pike-push-ups-peak.webp"
			}
		],
		"instructions": [
			"Start in a downward dog position with hips high and hands shoulder-width apart.",
			"Walk your feet closer to your hands.",
			"Bend your elbows and lower your head toward the floor.",
			"Keep your hips high throughout.",
			"Press back up until your arms are fully extended.",
			"Repeat for the desired number of reps."
		],
		"tips": [
			"The higher your hips, the more the shoulders work.",
			"Lower your head toward a spot slightly ahead of your hands.",
			"Walk your feet closer to your hands to progress toward handstand push-ups."
		]
	},
	"bodyweight_squat": {
		"repdbId": "bodyweight-squat",
		"repdbName": "Bodyweight Squat",
		"primaryMuscles": [
			"gluteus_maximus",
			"quadriceps"
		],
		"secondaryMuscles": [
			"erector_spinae",
			"gluteus_medius",
			"hamstrings"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/bodyweight-squat-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/bodyweight-squat-peak.webp"
			}
		],
		"instructions": [
			"Stand with feet shoulder-width apart and arms extended forward.",
			"Sit back and down by bending your hips and knees.",
			"Lower until your thighs are parallel to the floor.",
			"Drive through your heels to return to standing.",
			"Repeat for the desired number of reps."
		],
		"tips": [
			"Keep your weight spread across your whole foot.",
			"Track your knees in line with your toes.",
			"Keep your chest up to avoid rounding the upper back."
		]
	},
	"dumbbell_bench_press": {
		"repdbId": "db-bench-press",
		"repdbName": "Dumbbell Bench Press",
		"primaryMuscles": [
			"pectoralis_major"
		],
		"secondaryMuscles": [
			"anterior_deltoid",
			"triceps_brachii"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/db-bench-press-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/db-bench-press-peak.webp"
			}
		],
		"instructions": [
			"Lie on a flat bench holding a dumbbell in each hand at chest level.",
			"Press the dumbbells up until your arms are fully extended.",
			"Lower them slowly back to the start.",
			"Repeat."
		],
		"tips": [
			"Keep wrists neutral throughout.",
			"Squeeze your chest at the top of the movement."
		]
	},
	"dumbbell_incline_press": {
		"repdbId": "incline-db-press",
		"repdbName": "Incline Dumbbell Press",
		"primaryMuscles": [
			"pectoralis_major"
		],
		"secondaryMuscles": [
			"anterior_deltoid",
			"triceps_brachii"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/incline-db-press-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/incline-db-press-peak.webp"
			}
		],
		"instructions": [
			"Set bench to 30-degree incline and sit back with dumbbells at shoulder level.",
			"Press dumbbells up and together until arms are fully extended.",
			"Lower dumbbells back to shoulder level with control.",
			"Repeat."
		],
		"tips": [
			"Keep your wrists stacked directly over your elbows.",
			"Press up without banging the dumbbells together at the top.",
			"Keep your shoulder blades pulled back against the bench."
		]
	},
	"incline_chest_press_machine": {
		"repdbId": "chest-press-machine",
		"repdbName": "Machine Chest Press",
		"primaryMuscles": [
			"pectoralis_major"
		],
		"secondaryMuscles": [
			"anterior_deltoid",
			"triceps_brachii"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/chest-press-machine-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/chest-press-machine-peak.webp"
			}
		],
		"instructions": [
			"Sit in the machine with your back flat against the pad.",
			"Grip the handles at chest level.",
			"Push the handles forward until your arms are fully extended.",
			"Slowly return to the starting position.",
			"Repeat."
		],
		"tips": [
			"Adjust the seat so the handles line up with mid-chest.",
			"Keep your shoulder blades pulled back against the pad as you press.",
			"Press to full extension without forcefully locking your elbows."
		]
	},
	"dumbbell_shoulder_press": {
		"repdbId": "dumbbell-shoulder-press",
		"repdbName": "Dumbbell Shoulder Press",
		"primaryMuscles": [
			"anterior_deltoid",
			"lateral_deltoid"
		],
		"secondaryMuscles": [
			"trapezius",
			"triceps_brachii"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/dumbbell-shoulder-press-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/dumbbell-shoulder-press-peak.webp"
			}
		],
		"instructions": [
			"Sit or stand holding dumbbells at shoulder height, palms facing forward.",
			"Press both dumbbells overhead until arms are fully extended.",
			"Keep your core braced and avoid arching your lower back.",
			"Lower the dumbbells under control back to shoulder height.",
			"Do not let the dumbbells drift behind your head.",
			"Repeat for the desired number of reps."
		],
		"tips": [
			"Stack your wrists directly over your elbows throughout the press.",
			"Exhale as you press up and inhale as you lower.",
			"Keep your elbows slightly in front of your shoulders rather than flared wide."
		]
	},
	"dumbbell_row": {
		"repdbId": "single-arm-db-row",
		"repdbName": "Single-Arm Dumbbell Row",
		"primaryMuscles": [
			"latissimus_dorsi",
			"rhomboids"
		],
		"secondaryMuscles": [
			"biceps_brachii",
			"posterior_deltoid"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/single-arm-db-row-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/single-arm-db-row-peak.webp"
			}
		],
		"instructions": [
			"Place one knee and hand on a bench for support.",
			"Hold a dumbbell in the other hand with arm extended.",
			"Pull the dumbbell up toward your hip, squeezing your shoulder blade.",
			"Lower the dumbbell with control.",
			"Repeat on both sides."
		],
		"tips": [
			"Avoid rotating the torso to hoist the weight higher.",
			"Let your arm extend fully at the bottom for a complete stretch.",
			"Keep your back flat from head to hips throughout the set."
		]
	},
	"lat_pulldown": {
		"repdbId": "lat-pulldown",
		"repdbName": "Lat Pulldown",
		"primaryMuscles": [
			"latissimus_dorsi"
		],
		"secondaryMuscles": [
			"biceps_brachii",
			"posterior_deltoid",
			"rhomboids"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/lat-pulldown-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/lat-pulldown-peak.webp"
			}
		],
		"instructions": [
			"Sit at the lat pulldown machine with thighs secured under the pads.",
			"Grip the wide bar with an overhand grip.",
			"Pull the bar down to your upper chest, squeezing your lats.",
			"Slowly return the bar to the starting position.",
			"Repeat."
		],
		"tips": [
			"Drive your elbows down and back rather than pulling with your hands.",
			"Avoid leaning far back or using momentum to move the weight.",
			"Keep your chest lifted and shoulders down away from your ears."
		]
	},
	"seated_cable_row": {
		"repdbId": "seated-cable-row",
		"repdbName": "Seated Cable Row",
		"primaryMuscles": [
			"latissimus_dorsi",
			"rhomboids"
		],
		"secondaryMuscles": [
			"biceps_brachii",
			"erector_spinae",
			"posterior_deltoid"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/seated-cable-row-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/seated-cable-row-peak.webp"
			}
		],
		"instructions": [
			"Sit at the cable row station and place your feet on the footrests.",
			"Grip the handle and sit upright with a slight forward lean.",
			"Drive your elbows back and pull the handle toward your lower abdomen.",
			"Squeeze your shoulder blades together at the end of the pull.",
			"Extend your arms under control back to the starting position.",
			"Repeat for the desired number of reps."
		],
		"tips": [
			"Keep your torso upright with minimal rocking.",
			"Drive your elbows straight back, not out to the sides.",
			"Squeeze your shoulder blades together at the end of the pull."
		]
	},
	"dumbbell_lateral_raise": {
		"repdbId": "lateral-raise",
		"repdbName": "Dumbbell Lateral Raise",
		"primaryMuscles": [
			"lateral_deltoid"
		],
		"secondaryMuscles": [
			"anterior_deltoid"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/lateral-raise-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/lateral-raise-peak.webp"
			}
		],
		"instructions": [
			"Stand holding dumbbells at your sides.",
			"Raise the dumbbells out to the sides until arms are parallel to the floor.",
			"Lower under control.",
			"Repeat."
		],
		"tips": [
			"Slight bend in the elbows.",
			"Lead with your elbows, not your hands."
		]
	},
	"face_pull": {
		"repdbId": "face-pull",
		"repdbName": "Cable Face Pull",
		"primaryMuscles": [
			"posterior_deltoid",
			"rhomboids"
		],
		"secondaryMuscles": [
			"trapezius"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/face-pull-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/face-pull-peak.webp"
			}
		],
		"instructions": [
			"Attach a rope to a high cable pulley.",
			"Pull the rope toward your face, separating the ends.",
			"Squeeze your rear deltoids and external rotators.",
			"Return to the starting position with control.",
			"Repeat."
		],
		"tips": [
			"Keep your elbows high, roughly in line with your shoulders.",
			"Choose a light weight and prioritize control over load.",
			"Avoid leaning back or shrugging your shoulders as you pull."
		]
	},
	"bicep_curl": {
		"repdbId": "bicep-curl",
		"repdbName": "Dumbbell Bicep Curl",
		"primaryMuscles": [
			"biceps_brachii"
		],
		"secondaryMuscles": [
			"brachialis",
			"forearm_flexors"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/bicep-curl-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/bicep-curl-peak.webp"
			}
		],
		"instructions": [
			"Stand holding dumbbells at your sides, palms forward.",
			"Curl the weights up toward your shoulders.",
			"Squeeze at the top, then lower under control.",
			"Repeat."
		],
		"tips": [
			"Keep your elbows pinned to your sides.",
			"Avoid swinging the weights."
		]
	},
	"hammer_curl": {
		"repdbId": "hammer-curl",
		"repdbName": "Dumbbell Hammer Curl",
		"primaryMuscles": [
			"biceps_brachii",
			"brachialis"
		],
		"secondaryMuscles": [
			"forearm_flexors"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/hammer-curl-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/hammer-curl-peak.webp"
			}
		],
		"instructions": [
			"Stand holding dumbbells at your sides with palms facing each other.",
			"Curl the weights up while keeping your palms facing inward.",
			"Squeeze at the top, then lower under control.",
			"Repeat."
		],
		"tips": [
			"Keep your elbows pinned to your sides throughout.",
			"Keep your wrists straight and rigid throughout the curl.",
			"Avoid leaning back or swinging the weights up."
		]
	},
	"tricep_pushdown": {
		"repdbId": "tricep-pushdown",
		"repdbName": "Cable Tricep Pushdown",
		"primaryMuscles": [
			"triceps_brachii"
		],
		"secondaryMuscles": [],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/tricep-pushdown-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/tricep-pushdown-peak.webp"
			}
		],
		"instructions": [
			"Stand facing a cable machine with a straight bar attachment.",
			"Grip the bar and pin your elbows to your sides.",
			"Push the bar down until your arms are fully extended.",
			"Slowly return to the starting position.",
			"Repeat."
		],
		"tips": [
			"Keep your torso upright.",
			"Only your forearms should move."
		]
	},
	"overhead_tricep_extension": {
		"repdbId": "overhead-tricep-extension",
		"repdbName": "Overhead Tricep Extension",
		"primaryMuscles": [
			"triceps_brachii"
		],
		"secondaryMuscles": [],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/overhead-tricep-extension-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/overhead-tricep-extension-peak.webp"
			}
		],
		"instructions": [
			"Stand or sit holding a dumbbell overhead with both hands.",
			"Lower the dumbbell behind your head by bending your elbows.",
			"Extend your arms back to the starting position.",
			"Keep your elbows close to your head throughout.",
			"Repeat."
		],
		"tips": [
			"Keep your ribs down and avoid arching your lower back.",
			"Lower until you feel a deep stretch in your triceps.",
			"Check your grip is secure before lowering the dumbbell behind your head."
		]
	},
	"ab_wheel_rollout": {
		"repdbId": "ab-wheel-rollout",
		"repdbName": "Ab Wheel Rollout",
		"primaryMuscles": [
			"rectus_abdominis",
			"transverse_abdominis"
		],
		"secondaryMuscles": [
			"anterior_deltoid",
			"latissimus_dorsi",
			"obliques",
			"serratus_anterior"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/ab-wheel-rollout-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/ab-wheel-rollout-peak.webp"
			}
		],
		"instructions": [
			"Kneel on the floor and grip the ab wheel handles shoulder-width.",
			"Brace the core hard so the lower back stays neutral.",
			"Roll the wheel slowly forward, extending the body as far as you can control.",
			"Stop before the hips sag or the back arches.",
			"Pull the wheel back to the knees by contracting the abs."
		],
		"tips": [
			"Brace the core before each rep — do not let the lower back arch.",
			"Build range gradually, stopping short of any hip sag.",
			"Drop to a wall stop if you cannot control the bottom."
		]
	},
	"banded_pallof_press": {
		"repdbId": "banded-pallof-press",
		"repdbName": "Banded Pallof Press",
		"primaryMuscles": [
			"obliques",
			"transverse_abdominis"
		],
		"secondaryMuscles": [
			"anterior_deltoid",
			"erector_spinae",
			"gluteus_medius",
			"rectus_abdominis"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/banded-pallof-press-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/banded-pallof-press-peak.webp"
			}
		],
		"instructions": [
			"Anchor a resistance band at chest height and stand sideways to it with your feet shoulder-width apart, holding the band with both hands at the centre of your chest.",
			"Step away from the anchor until the band is under tension, with your knees slightly bent and your hips and shoulders facing forward.",
			"Press your hands straight out in front of your chest until your arms are fully extended, without letting your trunk turn toward the anchor.",
			"Hold for a moment with your body completely still.",
			"Bring your hands back to your chest under control.",
			"Complete the planned repetitions, then turn around and repeat on the other side."
		],
		"tips": [
			"The work is in keeping your torso still, not in the press itself; use a lighter band if your hips or shoulders twist.",
			"Stand tall with your ribs down and your glutes lightly squeezed.",
			"Step further from the anchor or use a thicker band to make it harder."
		]
	},
	"reverse_hyperextension": {
		"repdbId": "superman",
		"repdbName": "Superman",
		"primaryMuscles": [
			"erector_spinae",
			"gluteus_maximus"
		],
		"secondaryMuscles": [
			"hamstrings"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/superman-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/superman-peak.webp"
			}
		],
		"instructions": [
			"Lie face down with arms extended overhead.",
			"Simultaneously lift your arms, chest, and legs off the floor.",
			"Hold briefly at the top.",
			"Lower under control.",
			"Repeat."
		],
		"tips": [
			"Squeeze glutes as you lift.",
			"Avoid jerking movements."
		]
	},
	"hanging_leg_raise": {
		"repdbId": "hanging-leg-raise",
		"repdbName": "Hanging Leg Raise",
		"primaryMuscles": [
			"hip_flexors",
			"rectus_abdominis"
		],
		"secondaryMuscles": [
			"obliques"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/hanging-leg-raise-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/hanging-leg-raise-peak.webp"
			}
		],
		"instructions": [
			"Hang from a pull-up bar with an overhand grip.",
			"Raise your legs in front of you until they are parallel to the floor.",
			"Hold briefly, then lower with control.",
			"Avoid swinging.",
			"Repeat."
		],
		"tips": [
			"Curl your pelvis up at the top to fully engage your abs.",
			"Keep your shoulders engaged rather than hanging passively.",
			"Bend your knees to make the movement easier if needed."
		]
	},
	"captains_chair_knee_raise": {
		"repdbId": "captains-chair-knee-raise",
		"repdbName": "Captain's Chair Knee Raise",
		"primaryMuscles": [
			"hip_flexors",
			"rectus_abdominis"
		],
		"secondaryMuscles": [
			"obliques",
			"transverse_abdominis"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/captains-chair-knee-raise-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/captains-chair-knee-raise-peak.webp"
			}
		],
		"instructions": [
			"Position yourself in the captain's chair with your back flat against the pad and forearms on the armrests.",
			"Let your legs hang straight down.",
			"Engage your core and raise your knees toward your chest.",
			"Hold briefly at the top, then lower slowly to the starting position.",
			"Repeat for the desired reps."
		],
		"tips": [
			"Avoid swinging the legs for momentum.",
			"Exhale as you raise your knees.",
			"Keep your back pressed against the pad throughout."
		]
	},
	"cable_crunch": {
		"repdbId": "cable-crunch",
		"repdbName": "Cable Crunch",
		"primaryMuscles": [
			"rectus_abdominis"
		],
		"secondaryMuscles": [
			"obliques",
			"transverse_abdominis"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/cable-crunch-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/cable-crunch-peak.webp"
			}
		],
		"instructions": [
			"Kneel in front of a cable machine with a rope attachment at the top.",
			"Hold the rope near your forehead with elbows bent.",
			"Crunch down by flexing your spine and bringing your elbows to your thighs.",
			"Squeeze your abs hard at the bottom.",
			"Return to the start position and repeat."
		],
		"tips": [
			"Avoid pulling the rope down with your arms.",
			"Keep your hips fixed so movement comes from the spine.",
			"Exhale fully as you crunch down."
		]
	},
	"machine_crunch": {
		"repdbId": "machine-seated-crunch",
		"repdbName": "Machine Seated Crunch",
		"primaryMuscles": [
			"rectus_abdominis"
		],
		"secondaryMuscles": [
			"obliques",
			"transverse_abdominis"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/machine-seated-crunch-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/machine-seated-crunch-peak.webp"
			}
		],
		"instructions": [
			"Sit in the abdominal crunch machine and grip the handles.",
			"Position the chest pad against your upper body.",
			"Contract your abs to crunch your torso forward and down.",
			"Squeeze at the bottom of the movement.",
			"Return to the starting position with control.",
			"Repeat for the desired number of reps."
		],
		"tips": [
			"Initiate the movement with your abs, not your arms.",
			"Exhale as you crunch forward.",
			"Avoid using momentum by rocking your body."
		]
	},
	"dead_bug": {
		"repdbId": "dead-bug",
		"repdbName": "Dead Bug",
		"primaryMuscles": [
			"rectus_abdominis",
			"transverse_abdominis"
		],
		"secondaryMuscles": [
			"hip_flexors"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/dead-bug-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/dead-bug-peak.webp"
			}
		],
		"instructions": [
			"Lie on your back with arms extended toward the ceiling and knees at 90 degrees.",
			"Lower your right arm and left leg toward the floor while keeping the lower back pressed down.",
			"Return to start.",
			"Repeat on the other side.",
			"Alternate."
		],
		"tips": [
			"Press your lower back into the floor at all times.",
			"Move slowly."
		]
	},
	"russian_twist": {
		"repdbId": "russian-twist",
		"repdbName": "Russian Twist",
		"primaryMuscles": [
			"obliques",
			"rectus_abdominis"
		],
		"secondaryMuscles": [
			"hip_flexors"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/russian-twist-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/russian-twist-peak.webp"
			}
		],
		"instructions": [
			"Sit on the floor with knees bent, lean back slightly.",
			"Hold your hands together or hold a weight at chest level.",
			"Rotate your torso to one side, then the other.",
			"Keep your core braced throughout.",
			"Repeat."
		],
		"tips": [
			"Rotate from the torso rather than just swinging the arms.",
			"Keep your chest lifted and your spine long as you twist.",
			"Move at a controlled tempo instead of racing through reps."
		]
	},
	"hollow_body_hold": {
		"repdbId": "hollow-body-hold",
		"repdbName": "Hollow Body Hold",
		"primaryMuscles": [
			"rectus_abdominis"
		],
		"secondaryMuscles": [
			"hip_flexors",
			"obliques",
			"transverse_abdominis"
		],
		"difficulty": "intermediate",
		"images": [
			{
				"label": "Position",
				"src": "/demos/repdb/hollow-body-hold-main.webp"
			}
		],
		"instructions": [
			"Lie on your back with arms extended overhead and legs straight.",
			"Press the lower back firmly into the floor.",
			"Lift the shoulders, head, and legs slightly off the floor.",
			"Hold the position with arms and legs extended, body in a shallow banana shape.",
			"Hold for the prescribed time."
		],
		"tips": [
			"Keep the lower back glued to the floor — if it lifts, raise the legs higher.",
			"Tuck the chin slightly to engage the upper abs.",
			"Bend the knees to scale if the position breaks."
		]
	},
	"plank": {
		"repdbId": "plank",
		"repdbName": "Plank",
		"primaryMuscles": [
			"rectus_abdominis",
			"transverse_abdominis"
		],
		"secondaryMuscles": [
			"erector_spinae"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Position",
				"src": "/demos/repdb/plank-main.webp"
			}
		],
		"instructions": [
			"Place your forearms on the floor with elbows under your shoulders.",
			"Extend your legs back and rise onto your toes.",
			"Keep your body in a straight line from head to heels.",
			"Brace your core and squeeze your glutes.",
			"Hold the position for the desired duration.",
			"Lower your knees to exit the hold."
		],
		"tips": [
			"Do not let your hips sag or pike up.",
			"Squeeze your glutes and quads."
		]
	},
	"treadmill_walk": {
		"repdbId": "incline-treadmill-walk",
		"repdbName": "Incline Treadmill Walk",
		"primaryMuscles": [
			"gluteus_maximus",
			"quadriceps"
		],
		"secondaryMuscles": [
			"gastrocnemius",
			"hamstrings",
			"soleus"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Position",
				"src": "/demos/repdb/incline-treadmill-walk-main.webp"
			}
		],
		"instructions": [
			"Start the belt at a slow walking speed and step on, then raise the incline to your target gradient.",
			"Walk with a long, deliberate stride, rolling from heel to toe and pushing the belt away behind you with each step.",
			"Stand tall and lean from the ankles with the hill rather than folding forward at the waist.",
			"Keep at least one foot on the belt at all times — walk the hill, do not break into a jog.",
			"Let your arms swing naturally, or rest them lightly on the rails for balance without carrying your weight on them.",
			"Hold the gradient for the desired time, then lower the incline and walk level for a few minutes to finish."
		],
		"tips": [
			"Pick a speed you can still walk at. As soon as you need a flight phase to keep up, drop the speed or the incline — it is a walk, not a run.",
			"Hanging your bodyweight off the handrails removes most of the work the hill is there to create; touch them for balance only.",
			"The steep grade is what moves the effort from the quads into the glutes and hamstrings, so raise the incline before you raise the speed."
		]
	},
	"elliptical_cardio": {
		"repdbId": "elliptical-trainer",
		"repdbName": "Elliptical Trainer",
		"primaryMuscles": [
			"gluteus_maximus",
			"quadriceps"
		],
		"secondaryMuscles": [
			"gastrocnemius",
			"hamstrings",
			"latissimus_dorsi",
			"pectoralis_major",
			"soleus",
			"triceps_brachii"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Position",
				"src": "/demos/repdb/elliptical-trainer-main.webp"
			}
		],
		"instructions": [
			"Step onto the foot plates one at a time, holding the fixed centre post until you are steady, then take a moving handle in each hand.",
			"Start the pedals turning forward, keeping your whole foot down on the plate rather than lifting your heel.",
			"Push one handle away as the opposite foot travels forward, and pull the other back, so the arms and legs work in opposition.",
			"Stand tall with your hips over the pedals and your core braced instead of hanging back on the handles.",
			"Set the resistance and ramp so you can hold a smooth stride, and continue for the desired time or distance."
		],
		"tips": [
			"Drive the handles rather than letting the legs push them for you — the arm work is most of what makes the elliptical a full-body machine.",
			"Keep your heels down on the plates. Riding on the toes cramps the calves and cuts the glutes out of the stride.",
			"Pedalling backwards for part of the session shifts the emphasis toward the hamstrings and glutes and breaks up a long steady effort."
		]
	},
	"stationary_bike": {
		"repdbId": "stationary-bike",
		"repdbName": "Stationary Bike",
		"primaryMuscles": [
			"quadriceps"
		],
		"secondaryMuscles": [
			"gastrocnemius",
			"gluteus_maximus",
			"hamstrings",
			"soleus"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Position",
				"src": "/demos/repdb/stationary-bike-main.webp"
			}
		],
		"instructions": [
			"Set the saddle height so your knee stays slightly bent at the bottom of the pedal stroke, then sit down and place the balls of your feet on the pedals.",
			"Take the handlebars with a relaxed grip and sit tall, with your back neutral and your shoulders down.",
			"Push one pedal down and forward while the other rises, keeping the effort in your legs rather than pulling on the bars.",
			"Keep pedalling in a smooth, even circle at a steady cadence, breathing in rhythm with the stroke.",
			"Adjust the resistance to hold your target effort, and continue for the desired time or distance."
		],
		"tips": [
			"Set the saddle before you start: too low grinds the knees, too high rocks your hips side to side at the bottom of every stroke.",
			"Drive with the legs and keep the upper body quiet — gripping and hauling on the bars adds nothing but neck and shoulder tension.",
			"Raise the resistance rather than spinning the pedals loose and fast; a light flywheel at high cadence feels hard on the lungs but does little for the legs."
		]
	},
	"dynamic_warmup_mobility": {
		"repdbId": "worlds-greatest-stretch",
		"repdbName": "World's Greatest Stretch",
		"primaryMuscles": [
			"hamstrings",
			"hip_flexors"
		],
		"secondaryMuscles": [
			"adductors",
			"gluteus_maximus",
			"obliques"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/worlds-greatest-stretch-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/worlds-greatest-stretch-peak.webp"
			}
		],
		"instructions": [
			"Start in a push-up position with your hands under your shoulders and your body in a straight line.",
			"Step one foot forward, outside the same-side hand, into a deep lunge and keep the back leg straight.",
			"Keep the hand on the back-leg side planted under your shoulder and sink your hips toward the floor.",
			"Rotate your chest toward the front leg, lifting the arm on that side up until it points at the ceiling, and follow your hand with your eyes.",
			"Hold the open position for a breath, then lower your hand back to the floor.",
			"Step back to the push-up position and repeat on the other side, alternating sides for the planned repetitions."
		],
		"tips": [
			"Keep the back knee off the floor and the back leg active so the stretch runs through the front of the hip.",
			"Rotate from the upper back rather than leaning sideways; the hips stay square and low throughout.",
			"Move slowly and breathe out as you rotate; the stretch should feel open and controlled, never forced."
		]
	},
	"shoulder_dislocates_prep": {
		"repdbId": "band-pull-apart",
		"repdbName": "Band Pull Apart",
		"primaryMuscles": [
			"posterior_deltoid"
		],
		"secondaryMuscles": [
			"rhomboids",
			"trapezius"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/band-pull-apart-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/band-pull-apart-peak.webp"
			}
		],
		"instructions": [
			"Stand holding a light resistance band with both hands, arms extended straight in front at shoulder height.",
			"Hands start shoulder-width apart, palms facing down.",
			"Keeping arms straight, pull the band apart by driving the hands out to the sides.",
			"Finish with the band touching your chest and the shoulder blades squeezed together.",
			"Return slowly to the starting position and repeat."
		],
		"tips": [
			"Lead the movement with the little fingers — this externally rotates the shoulders.",
			"Use a band light enough to do 15–30 clean reps; this is a high-rep prehab exercise."
		]
	},
	"jump_rope_warmup": {
		"repdbId": "jump-rope",
		"repdbName": "Jump Rope",
		"primaryMuscles": [
			"gastrocnemius",
			"soleus"
		],
		"secondaryMuscles": [
			"forearm_flexors",
			"quadriceps"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Position",
				"src": "/demos/repdb/jump-rope-main.webp"
			}
		],
		"instructions": [
			"Hold a jump rope handle in each hand with the rope behind you.",
			"Swing the rope overhead and forward in a smooth arc.",
			"Hop just high enough for the rope to pass under your feet.",
			"Land softly on the balls of the feet, knees slightly bent.",
			"Keep a steady rhythm for the prescribed interval."
		],
		"tips": [
			"Use the wrists to spin the rope, not the shoulders.",
			"Hop low — only an inch or two off the floor.",
			"Stay tall with elbows close to the sides."
		]
	},
	"lying_leg_raise": {
		"repdbId": "lying-leg-raise",
		"repdbName": "Lying Leg Raise",
		"primaryMuscles": [
			"hip_flexors",
			"rectus_abdominis"
		],
		"secondaryMuscles": [
			"obliques",
			"transverse_abdominis"
		],
		"difficulty": "beginner",
		"images": [
			{
				"label": "Start",
				"src": "/demos/repdb/lying-leg-raise-start.webp"
			},
			{
				"label": "Peak",
				"src": "/demos/repdb/lying-leg-raise-peak.webp"
			}
		],
		"instructions": [
			"Lie flat on your back with legs straight and hands under your lower back or gripping a stable surface behind your head.",
			"Keeping your legs together and core braced, raise them to vertical (or as high as flexibility allows).",
			"Pause briefly at the top.",
			"Lower your legs slowly toward the floor without letting them touch.",
			"Repeat for the desired reps."
		],
		"tips": [
			"Press your lower back into the floor throughout to protect the lumbar spine.",
			"Avoid swinging — control the descent to maximize tension.",
			"Bend the knees slightly if hamstring flexibility is a limiting factor."
		]
	}
};

export function buildYoutubeSearchUrl(exerciseName: string): string {
	const q = (exerciseName || '').trim();
	const query = q ? `${q} exercise form` : 'strength training exercise form';
	return `https://www.youtube.com/results?search_query=${encodeURIComponent(query)}`;
}

export function formatMuscleLabel(muscle: string): string {
	return muscle
		.split('_')
		.filter(Boolean)
		.map((part) => part.charAt(0).toUpperCase() + part.slice(1))
		.join(' ');
}

/**
 * Resolves static RepDB demonstration art and form cues for a catalog slug or fallback name/alias.
 */
export function resolveExerciseDemo(slug?: string, name?: string): ResolvedExerciseDemo {
	const cleanSlug = (slug || '').trim();
	const cleanName = (name || '').trim();

	if (cleanSlug && cleanSlug !== 'custom' && EXERCISE_DEMO_BY_SLUG[cleanSlug]) {
		const demo = EXERCISE_DEMO_BY_SLUG[cleanSlug];
		const displayName = cleanName || demo.repdbName;
		return {
			slug: cleanSlug,
			displayName,
			demo,
			youtubeSearchUrl: buildYoutubeSearchUrl(displayName)
		};
	}

	const matched = findCatalogExerciseByNameOrAlias(cleanName);
	if (matched && EXERCISE_DEMO_BY_SLUG[matched.slug]) {
		const demo = EXERCISE_DEMO_BY_SLUG[matched.slug];
		const displayName = cleanName || matched.name;
		return {
			slug: matched.slug,
			displayName,
			demo,
			youtubeSearchUrl: buildYoutubeSearchUrl(displayName)
		};
	}

	const displayName = cleanName || (cleanSlug === 'custom' ? 'Custom Exercise' : 'Exercise Demo');
	return {
		slug: cleanSlug || 'custom',
		displayName,
		demo: null,
		youtubeSearchUrl: buildYoutubeSearchUrl(displayName)
	};
}
