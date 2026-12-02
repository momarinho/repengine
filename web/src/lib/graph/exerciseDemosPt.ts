export interface ExerciseDemoPt {
	namePt: string;
	instructionsPt: string[];
	tipsPt: string[];
}

export const MUSCLE_LABELS_PT: Record<string, string> = {
	abductors: 'Abdutores',
	adductors: 'Adutores',
	anterior_deltoid: 'Deltoide Anterior',
	biceps_brachii: 'Bíceps Braquial',
	brachialis: 'Braquial',
	erector_spinae: 'Eretores da Espinha',
	forearm_flexors: 'Flexores do Antebraço',
	gastrocnemius: 'Gastrocnêmio (Panturrilha)',
	gluteus_maximus: 'Glúteo Máximo',
	gluteus_medius: 'Glúteo Médio',
	hamstrings: 'Posteriores de Coxa',
	hip_flexors: 'Flexores do Quadril',
	lateral_deltoid: 'Deltoide Lateral',
	latissimus_dorsi: 'Latíssimo do Dorso',
	obliques: 'Oblíquos',
	pectoralis_major: 'Peitoral Maior',
	posterior_deltoid: 'Deltoide Posterior',
	quadriceps: 'Quadríceps',
	rectus_abdominis: 'Reto Abdominal',
	rhomboids: 'Romboides',
	serratus_anterior: 'Serrátil Anterior',
	soleus: 'Sóleo',
	transverse_abdominis: 'Transverso do Abdômen',
	trapezius: 'Trapézio',
	triceps_brachii: 'Tríceps Braquial'
};

export const DIFFICULTY_LABELS_PT: Record<string, string> = {
	beginner: 'Iniciante',
	intermediate: 'Intermediário',
	advanced: 'Avançado'
};

export const FRAME_LABELS_PT: Record<string, string> = {
	Start: 'Início',
	Peak: 'Pico',
	Position: 'Posição'
};

export function formatMuscleLabelPt(muscle: string): string {
	if (MUSCLE_LABELS_PT[muscle]) return MUSCLE_LABELS_PT[muscle];
	return muscle
		.split('_')
		.filter(Boolean)
		.map((part) => part.charAt(0).toUpperCase() + part.slice(1))
		.join(' ');
}

export const EXERCISE_DEMO_PT: Record<string, ExerciseDemoPt> = {
	barbell_squat: {
		namePt: 'Agachamento Livre com Barra',
		instructionsPt: [
			'Posicione a barra sobre a parte superior do trapézio.',
			'Retire do rack e dê um passo atrás com os pés na largura dos ombros.',
			'Trave o core e agache até as coxas ficarem paralelas ao solo.',
			'Empurre o chão pelos calcanhares para voltar à posição em pé.',
			'Repita pelo número planejado de repetições.'
		],
		tipsPt: [
			'Mantenha o peito aberto durante todo o movimento.',
			'Empurre os joelhos para fora acompanhando a direção dos pés.'
		]
	},
	barbell_front_squat: {
		namePt: 'Agachamento Frontal com Barra',
		instructionsPt: [
			'Apoie a barra na parte anterior dos deltoides com os cotovelos bem altos.',
			'Agache mantendo o tronco ereto até as coxas ficarem paralelas ao chão.',
			'Suba empurrando pelos pés com controle.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha os cotovelos altos para a barra não escorregar para frente.',
			'Um tronco mais vertical aumenta a ativação do quadríceps.'
		]
	},
	barbell_deadlift: {
		namePt: 'Levantamento Terra com Barra',
		instructionsPt: [
			'Fique com os pés na largura do quadril e a barra sobre o meio do pé.',
			'Flexione o quadril para trás e segure a barra.',
			'Trave o core e suba estendendo quadril e joelhos juntos.',
			'Fique ereto no topo e retorne a barra ao chão com controle.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha a barra bem rente ao corpo o tempo todo.',
			'Não arredonde a lombar durante a puxada ou descida.'
		]
	},
	barbell_romanian_deadlift: {
		namePt: 'Stiff / RDL com Barra',
		instructionsPt: [
			'Em pé, segure a barra na linha do quadril com pegada pronada.',
			'Empurre o quadril para trás mantendo as pernas quase estendidas (leve flexão nos joelhos).',
			'Desça a barra rente às pernas até sentir alongar os posteriores.',
			'Empurre o quadril para frente para retornar à posição inicial.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha a coluna neutra e evite arredondar a lombar.',
			'Preserve o mesmo leve ângulo nos joelhos do início ao fim da repetição.',
			'Desça apenas até onde sua mobilidade de posteriores permitir.'
		]
	},
	dumbbell_romanian_deadlift: {
		namePt: 'RDL com Halteres',
		instructionsPt: [
			'Segure os halteres à frente das coxas com joelhos levemente flexionados.',
			'Empurre os glúteos para trás fazendo a dobradiça de quadril.',
			'Desça os halteres rente às pernas até alongar bem os posteriores.',
			'Mantenha as costas firmes e os ombros encaixados para trás.',
			'Empurre o quadril à frente para subir.',
			'Repita pelo número planejado de repetições.'
		],
		tipsPt: [
			'Mantenha o ângulo do joelho constante; é dobradiça de quadril, não agachamento.',
			'Recolha levemente o queixo para alinhar a cervical à coluna.',
			'Contraia os glúteos no topo sem jogar a lombar para trás.'
		]
	},
	single_leg_rdl: {
		namePt: 'RDL Unilateral com Halter',
		instructionsPt: [
			'Apoie-se em uma perna segurando o halter na mão oposta.',
			'Deixe o braço livre ao lado para equilíbrio e o outro pé sem tocar o chão.',
			'Flexione o quadril da perna de apoio para trás enquanto a perna livre estende atrás como contrapeso.',
			'Mantenha o quadril quadrado para o chão — não gire para o lado.',
			'Desça o halter em direção ao pé de apoio sentindo alongar o posterior.',
			'Empurre o quadril à frente para voltar em pé com controle.',
			'Complete todas as repetições de um lado antes de trocar.'
		],
		tipsPt: [
			'Comece mais leve do que imagina — o limite costuma ser equilíbrio e antirrotação.',
			'Se o quadril abrir para o lado, pause e reajuste; amplitude limpa vale mais.',
			'Fixar o olhar em um ponto no chão à frente ajuda muito no equilíbrio.'
		]
	},
	barbell_hip_thrust: {
		namePt: 'Elevação Pélvica com Barra',
		instructionsPt: [
			'Sente-se no chão com a parte superior das costas apoiada no banco e a barra sobre o quadril.',
			'Empurre o quadril para cima até as coxas ficarem paralelas ao chão.',
			'Contraia forte os glúteos no topo.',
			'Desça o quadril com controle.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha o queixo recolhido e as costelas fechadas no topo.',
			'Termine com as canelas verticais, fazendo força pelos calcanhares.',
			'Atinja extensão completa do quadril sem hiperextender a lombar.'
		]
	},
	machine_hip_thrust: {
		namePt: 'Elevação Pélvica no Smith',
		instructionsPt: [
			'Posicione um banco reto paralelo à barra do Smith, alinhado à dobra do quadril.',
			'Ajuste a barra baixa o suficiente para entrar sentado no chão com as costas no banco.',
			'Encaixe o quadril sob a barra (use proteção se precisar), pés firmes na largura do quadril e destrave.',
			'Empurre pelos calcanhares e estenda o quadril até alinhar coxas e tronco, contraindo os glúteos.',
			'Desça o quadril com controle até quase tocar o chão e repita.'
		],
		tipsPt: [
			'Alinhe o banco antes de carregar peso, pois a barra do Smith só sobe e desce em linha reta.',
			'Regule as travas de segurança na base do movimento para sair facilmente.',
			'Olhe para um ponto à frente (não para o teto) para evitar hiperextensão lombar.'
		]
	},
	barbell_lunge: {
		namePt: 'Afundo / Passada com Barra',
		instructionsPt: [
			'Apoie a barra na parte superior das costas e fique ereto.',
			'Dê um passo largo à frente com uma das pernas.',
			'Desça o joelho de trás em direção ao chão até a coxa da frente ficar paralela.',
			'Empurre pelo calcanhar da frente para retornar à posição em pé.',
			'Conclua as repetições de um lado e troque (ou alterne).'
		],
		tipsPt: [
			'Dê um passo longo o bastante para o joelho da frente permanecer sobre o tornozelo.',
			'Mantenha tronco firme e core travado sob a barra.',
			'Empurre o chão com o calcanhar da frente, não apenas com a ponta do pé.'
		]
	},
	bulgarian_split_squat: {
		namePt: 'Agachamento Búlgaro',
		instructionsPt: [
			'Em frente a um banco, apoie o peito de um dos pés atrás sobre o banco.',
			'Segure halteres ao lado do corpo.',
			'Desça até a coxa da perna da frente ficar paralela ao solo.',
			'Empurre pelo calcanhar da frente para subir.',
			'Repita dos dois lados.'
		],
		tipsPt: [
			'Concentre a maior parte do peso na perna da frente.',
			'Alinhe o joelho na direção da ponta do pé sem deixar cair para dentro.',
			'Mantenha o quadril quadrado para frente sem girar em direção ao banco.'
		]
	},
	smith_machine_squat: {
		namePt: 'Agachamento no Smith',
		instructionsPt: [
			'Ajuste a barra do Smith na altura dos ombros e entre por baixo.',
			'Apoie a barra no trapézio superior e destrave.',
			'Posicione os pés na largura dos ombros, levemente à frente da linha da barra.',
			'Desça até as coxas ficarem paralelas ao chão.',
			'Empurre pelos calcanhares para subir.',
			'Repita pelo número planejado de repetições.'
		],
		tipsPt: [
			'Mantenha os joelhos alinhados aos pés durante toda a descida e subida.',
			'Trave o core e mantenha o peito erguido.',
			'Ajuste os pinos de segurança logo abaixo da sua profundidade máxima.'
		]
	},
	leg_press: {
		namePt: 'Leg Press',
		instructionsPt: [
			'Sente-se no leg press com os pés na largura dos ombros sobre a plataforma.',
			'Solte as travas e desça a plataforma flexionando os joelhos.',
			'Empurre a plataforma de volta até quase estender as pernas.',
			'Não trave totalmente os joelhos no topo.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha lombar e quadril colados ao encosto o tempo todo.',
			'Desça apenas até onde o quadril não saia do banco.',
			'Faça força por todo o pé, não só pela ponta dos dedos.'
		]
	},
	leg_extension: {
		namePt: 'Cadeira Extensora',
		instructionsPt: [
			'Sente-se na cadeira extensora com os tornozelos atrás do rolo.',
			'Estenda as pernas até ficarem retas.',
			'Contraia forte o quadríceps no topo.',
			'Desça o peso com controle.',
			'Repita.'
		],
		tipsPt: [
			'Ajuste o banco para que os joelhos fiquem alinhados ao eixo de rotação da máquina.',
			'Mantenha as costas apoiadas no encosto.',
			'Evite dar trancos ou usar impulso para subir a carga.'
		]
	},
	leg_curl: {
		namePt: 'Mesa Flexora',
		instructionsPt: [
			'Deite-se de bruços na mesa flexora com os tornozelos sob o rolo.',
			'Flexione os joelhos levando os calcanhares em direção aos glúteos.',
			'Contraia os posteriores no topo.',
			'Desça com controle.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha o quadril pressionado contra o banco durante toda a série.',
			'Evite dar trancos levantando a lombar.',
			'Use amplitude completa sem deixar as placas baterem no fim.'
		]
	},
	seated_leg_curl: {
		namePt: 'Cadeira Flexora',
		instructionsPt: [
			'Ajuste o encosto e o rolo para que seus joelhos alinhem com o eixo da máquina.',
			'Sente-se ereto, apoie os tornozelos sobre o rolo e segure as alças.',
			'Puxe as pernas para baixo e para trás o máximo que a máquina permitir.',
			'Pause no pico da contração e volte devagar à posição inicial.',
			'Repita pelo número planejado de repetições.'
		],
		tipsPt: [
			'Mantenha as costas firmes contra o encosto.',
			'Puxar a ponta dos pés em direção às canelas aumenta a ativação dos posteriores.',
			'Controle a volta — não deixe o peso puxar suas pernas rápido.'
		]
	},
	hip_abduction: {
		namePt: 'Cadeira Abdutora',
		instructionsPt: [
			'Sente-se na máquina com os apoios na parte externa das coxas.',
			'Afaste as pernas contra a resistência.',
			'Segure brevemente na abertura máxima.',
			'Retorne à posição inicial com controle.',
			'Repita.'
		],
		tipsPt: [
			'Sente-se ereto com as costas apoiadas no encosto.',
			'Não deixe as placas baterem entre as repetições.',
			'Escolha uma carga que permita amplitude completa.'
		]
	},
	standing_calf_raise: {
		namePt: 'Panturrilha em Pé',
		instructionsPt: [
			'Apoie a ponta dos pés na borda de um degrau ou máquina de panturrilha.',
			'Desça os calcanhares abaixo do nível da plataforma.',
			'Suba na ponta dos pés contraindo forte.',
			'Desça devagar.',
			'Repita.'
		],
		tipsPt: [
			'Faça uma pausa no topo para maximizar a contração.',
			'Descer totalmente o calcanhar aumenta a amplitude do estímulo.'
		]
	},
	seated_calf_raise: {
		namePt: 'Panturrilha Sentado',
		instructionsPt: [
			'Sente-se na máquina com os apoios posicionados sobre as coxas.',
			'Desça os calcanhares o máximo possível.',
			'Suba na ponta dos pés até o topo.',
			'Desça com controle.',
			'Repita.'
		],
		tipsPt: [
			'O joelho flexionado reduz a ação do gastrocnêmio e foca mais o sóleo.',
			'Use amplitude completa em cada repetição.'
		]
	},
	barbell_bench_press: {
		namePt: 'Supino Reto com Barra',
		instructionsPt: [
			'Deite-se no banco reto com os olhos alinhados abaixo da barra.',
			'Segure a barra um pouco mais aberta que a largura dos ombros.',
			'Retire a barra do suporte e desça até o meio do peito.',
			'Empurre a barra de volta até estender os braços.',
			'Repita pelo número planejado de repetições.'
		],
		tipsPt: [
			'Mantenha os pés firmes no chão.',
			'Preserve um leve arco natural na lombar com escápulas retraídas.',
			'Use o apoio das pernas (leg drive) para estabilizar o tronco.'
		]
	},
	barbell_floor_press: {
		namePt: 'Supino no Chão (Floor Press)',
		instructionsPt: [
			'Deite-se no chão posicionado sob a barra no rack.',
			'Tire a barra e desça em direção ao peito até os tríceps/braços tocarem o chão.',
			'Pause brevemente e empurre de volta até estender os braços.',
			'Repita.'
		],
		tipsPt: [
			'O toque dos braços no chão cria um limite natural que protege o ombro.',
			'Excelente para fortalecer a metade final do supino (lockout).'
		]
	},
	barbell_incline_bench_press: {
		namePt: 'Supino Inclinado com Barra',
		instructionsPt: [
			'Deite-se no banco inclinado ajustado entre 30 e 45 graus.',
			'Segure a barra um pouco além da largura dos ombros e tire do rack.',
			'Desça a barra até a parte superior do peito.',
			'Empurre de volta até estender os braços.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha as escápulas fechadas e encaixadas no banco.',
			'Não deixe a barra quicar no peito.',
			'Mantenha pés firmes no chão e glúteos apoiados no banco.'
		]
	},
	barbell_overhead_press: {
		namePt: 'Desenvolvimento Militar (OHP)',
		instructionsPt: [
			'Em pé com os pés na largura dos ombros, segure a barra na altura da clavícula.',
			'Trave o core e empurre a barra acima da cabeça.',
			'Finalize o topo com a barra alinhada sobre o meio do pé.',
			'Desça a barra de volta até a altura da clavícula.',
			'Repita.'
		],
		tipsPt: [
			'Não incline o tronco excessivamente para trás.',
			'Contraia glúteos e abdômen para dar estabilidade.'
		]
	},
	barbell_bent_over_row: {
		namePt: 'Remada Curvada com Barra',
		instructionsPt: [
			'Flexione o quadril inclinando o tronco à frente com joelhos levemente dobrados.',
			'Segure a barra um pouco além da largura dos ombros.',
			'Puxe a barra até a parte inferior do peito/abdômen superior fechando as escápulas.',
			'Desça a barra com controle.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha o tronco inclinado a cerca de 45 graus.',
			'Não use balanço do corpo para roubar na carga.'
		]
	},
	pendlay_row: {
		namePt: 'Remada Pendlay',
		instructionsPt: [
			'Coloque a barra carregada apoiada no chão.',
			'Incline o quadril até o tronco ficar paralelo ao solo, joelhos levemente dobrados.',
			'Segure a barra em pegada pronada um pouco além da largura dos ombros.',
			'Puxe a barra de forma explosiva até a parte baixa do peito.',
			'Volte a barra ao chão com controle e faça uma breve pausa antes da próxima rep.',
			'Repita.'
		],
		tipsPt: [
			'Apoie a barra morta no chão a cada repetição — sem quicar.',
			'Mantenha o tronco firme próximo de 90 graus sem levantar o peito.',
			'Puxe os cotovelos para cima e para trás, não abertos para os lados.'
		]
	},
	close_grip_bench_press: {
		namePt: 'Supino Fechado',
		instructionsPt: [
			'Deite-se no banco reto e segure a barra na largura dos ombros.',
			'Desça a barra até a parte baixa do peito mantendo os cotovelos próximos ao corpo.',
			'Empurre de volta até estender os braços.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha os cotovelos fechados para maximizar o trabalho do tríceps.',
			'Evite pegar fechado demais para não sobrecarregar os punhos.'
		]
	},
	ring_push_up: {
		namePt: 'Flexão nas Argolas',
		instructionsPt: [
			'Regule as argolas logo acima do chão.',
			'Segure as argolas e entre em posição de prancha com os braços estendidos.',
			'Desça o peito entre as argolas mantendo os cotovelos próximos ao tronco.',
			'Empurre de volta até estender totalmente os braços.',
			'Repita pelo número prescrito de repetições.'
		],
		tipsPt: [
			'Gire as argolas levemente para fora no topo (RTO) para ativar mais o peitoral.',
			'Trave bem o core — as argolas amplificam qualquer instabilidade.',
			'Apoie os joelhos se precisar facilitar a carga.'
		]
	},
	push_up: {
		namePt: 'Flexão de Braços',
		instructionsPt: [
			'Comece em posição de prancha alta com as mãos na largura dos ombros.',
			'Desça o corpo até o peito quase tocar o chão.',
			'Empurre o chão voltando à posição inicial.',
			'Mantenha o corpo alinhado da cabeça aos calcanhares o tempo todo.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha os cotovelos em diagonal (~45°) junto ao corpo em vez de abrir a 90°.',
			'Trave abdômen e glúteos para o quadril não cair.',
			'Mantenha o pescoço neutro olhando um pouco à frente das mãos.'
		]
	},
	pull_up: {
		namePt: 'Barra Fixa Pronada (Pull-Up)',
		instructionsPt: [
			'Pendure-se na barra com pegada pronada (palmas à frente), um pouco além dos ombros.',
			'Puxe o corpo para cima até o queixo passar da barra.',
			'Desça com controle até estender totalmente os braços.',
			'Repita.'
		],
		tipsPt: [
			'Evite balançar as pernas ou usar impulso (kipping).',
			'Ative as dorsais pensando em puxar os cotovelos para baixo.'
		]
	},
	chin_up: {
		namePt: 'Barra Fixa Supinada (Chin-Up)',
		instructionsPt: [
			'Pendure-se na barra com pegada supinada (palmas para você) na largura dos ombros.',
			'Puxe o corpo para cima até o queixo passar da barra.',
			'Desça com controle.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha o core contraído durante toda a execução.',
			'Evite balanço excessivo do tronco.'
		]
	},
	inverted_row: {
		namePt: 'Remada Invertida (Argolas / Barra)',
		instructionsPt: [
			'Ajuste as argolas ou barra na altura aproximada da cintura.',
			'Posicione-se por baixo segurando com pegada um pouco mais aberta que os ombros.',
			'Fique pendurado com braços esticados, calcanhares no chão e corpo reto.',
			'Puxe o peito até a barra/argolas fechando bem as escápulas.',
			'Desça com controle até estender os braços.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha o abdômen travado para o quadril não afundar.',
			'Para dificultar, eleve os pés; para facilitar, dobre os joelhos ou caminhe para trás.',
			'Faça uma breve pausa no topo com o peito junto às argolas/barra.'
		]
	},
	ring_dips: {
		namePt: 'Paralelas nas Argolas (Ring Dips)',
		instructionsPt: [
			'Sustente-se sobre as argolas com os braços estendidos.',
			'Desça o corpo dobrando os cotovelos até os braços ficarem paralelos ao chão.',
			'Empurre de volta à posição inicial.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha as argolas bem próximas ao corpo.',
			'Gire as argolas para fora no topo para maior ativação de peitoral e estabilidade.'
		]
	},
	parallel_bar_dips: {
		namePt: 'Paralelas (Dips)',
		instructionsPt: [
			'Segure as barras paralelas e suba até travar os braços no topo.',
			'Incline levemente o tronco à frente.',
			'Desça dobrando os cotovelos até a linha dos ombros ficar abaixo dos cotovelos.',
			'Empurre de volta à posição inicial.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha os ombros empurrados para baixo, longe das orelhas.',
			'Dobre os joelhos e cruze os tornozelos para reduzir balanço.',
			'Pare a descida se sentir pinçamento na frente do ombro.'
		]
	},
	pike_push_up: {
		namePt: 'Flexão Pike (Ombros)',
		instructionsPt: [
			'Comece em V invertido com o quadril bem alto e mãos na largura dos ombros.',
			'Aproxime um pouco os pés das mãos.',
			'Flexione os cotovelos levando a cabeça à frente em direção ao chão.',
			'Mantenha o quadril alto durante todo o movimento.',
			'Empurre de volta até estender totalmente os braços.',
			'Repita pelo número planejado.'
		],
		tipsPt: [
			'Quanto mais alto o quadril, maior a sobrecarga nos ombros.',
			'Desça a cabeça à frente das mãos formando um triângulo, não entre elas.',
			'Aproxime mais os pés para progredir rumo à flexão em parada de mão.'
		]
	},
	bodyweight_squat: {
		namePt: 'Agachamento Livre Peso Corporal',
		instructionsPt: [
			'Fique em pé com pés na largura dos ombros e braços estendidos à frente.',
			'Empurre o quadril para trás e flexione os joelhos.',
			'Desça até as coxas ficarem paralelas ao chão.',
			'Empurre pelos calcanhares para voltar em pé.',
			'Repita pelo número planejado de repetições.'
		],
		tipsPt: [
			'Distribua o peso por todo o pé.',
			'Alinhe os joelhos com as pontas dos pés.',
			'Mantenha o peito erguido para não curvar a parte alta das costas.'
		]
	},
	dumbbell_bench_press: {
		namePt: 'Supino Reto com Halteres',
		instructionsPt: [
			'Deite-se no banco reto segurando um halter em cada mão na linha do peito.',
			'Empurre os halteres para cima até estender os braços.',
			'Desça devagar de volta à posição inicial.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha os punhos neutros e firmes durante todo o movimento.',
			'Contraia o peitoral no topo.'
		]
	},
	dumbbell_incline_press: {
		namePt: 'Supino Inclinado com Halteres',
		instructionsPt: [
			'Ajuste o banco a ~30° e apoie as costas segurando os halteres na linha dos ombros.',
			'Empurre os halteres para cima e levemente para dentro até estender os braços.',
			'Desça os halteres com controle até a linha do peito/ombros.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha os punhos alinhados diretamente acima dos cotovelos.',
			'Suba sem bater um halter no outro no topo.',
			'Mantenha as escápulas encaixadas no encosto.'
		]
	},
	incline_chest_press_machine: {
		namePt: 'Supino Máquina',
		instructionsPt: [
			'Sente-se na máquina com as costas bem apoiadas no encosto.',
			'Segure as alças na altura do peito.',
			'Empurre à frente até quase estender os braços.',
			'Retorne devagar à posição inicial.',
			'Repita.'
		],
		tipsPt: [
			'Regule o banco para que as alças fiquem alinhadas ao meio do peito.',
			'Mantenha as escápulas fechadas contra o encosto.',
			'Estenda sem travar os cotovelos de forma brusca.'
		]
	},
	dumbbell_shoulder_press: {
		namePt: 'Desenvolvimento com Halteres',
		instructionsPt: [
			'Sentado ou em pé, segure os halteres na altura dos ombros com palmas à frente.',
			'Empurre os dois halteres acima da cabeça até estender os braços.',
			'Mantenha o core firme evitando arquear a lombar.',
			'Desça os halteres com controle de volta aos ombros.',
			'Não deixe os halteres irem para trás da linha da cabeça.',
			'Repita pelo número planejado.'
		],
		tipsPt: [
			'Mantenha os punhos alinhados diretamente acima dos cotovelos.',
			'Expire ao empurrar e inspire na descida.',
			'Deixe os cotovelos levemente à frente do tronco, não totalmente abertos.'
		]
	},
	dumbbell_row: {
		namePt: 'Remada Unilateral (Serrote)',
		instructionsPt: [
			'Apoie um joelho e a mão do mesmo lado no banco para suporte.',
			'Segure o halter na outra mão com o braço estendido.',
			'Puxe o halter em direção ao quadril fechando a escápula.',
			'Desça o halter com controle.',
			'Repita dos dois lados.'
		],
		tipsPt: [
			'Evite girar o tronco para subir mais peso.',
			'Deixe o braço estender totalmente embaixo para alongar bem a dorsal.',
			'Mantenha as costas retas da cabeça ao quadril durante toda a série.'
		]
	},
	lat_pulldown: {
		namePt: 'Puxada Alta (Pulley Frente)',
		instructionsPt: [
			'Sente-se no pulley com as coxas bem travadas sob o apoio.',
			'Segure a barra aberta em pegada pronada.',
			'Puxe a barra até a parte superior do peito contraindo as dorsais.',
			'Retorne a barra devagar até estender os braços.',
			'Repita.'
		],
		tipsPt: [
			'Pense em puxar os cotovelos para baixo e para trás em vez de puxar com as mãos.',
			'Evite inclinar muito para trás usando impulso.',
			'Mantenha peito aberto e ombros longe das orelhas.'
		]
	},
	seated_cable_row: {
		namePt: 'Remada Baixa no Cabo',
		instructionsPt: [
			'Sente-se na máquina de remada e apoie os pés na plataforma.',
			'Segure o triângulo/pegador e sente-se ereto.',
			'Puxe os cotovelos para trás trazendo o pegador em direção ao umbigo/abdômen inferior.',
			'Esprema as escápulas juntas no final da puxada.',
			'Estenda os braços com controle até a posição inicial.',
			'Repita pelo número planejado.'
		],
		tipsPt: [
			'Mantenha o tronco ereto com o mínimo de balanço.',
			'Leve os cotovelos rentes ao corpo para trás, sem abrir para os lados.',
			'Valorize a contração das escápulas no final de cada repetição.'
		]
	},
	dumbbell_lateral_raise: {
		namePt: 'Elevação Lateral com Halteres',
		instructionsPt: [
			'Em pé, segure os halteres ao lado do corpo.',
			'Eleve os braços para os lados até ficarem paralelos ao chão.',
			'Desça com controle.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha os cotovelos levemente flexionados.',
			'Conduza a subida pelos cotovelos, não pelas mãos.'
		]
	},
	face_pull: {
		namePt: 'Face Pull no Cabo',
		instructionsPt: [
			'Prenda a corda na polia alta.',
			'Puxe a corda em direção ao rosto afastando as pontas.',
			'Contraia o deltoide posterior e os rotadores externos no final.',
			'Retorne à posição inicial com controle.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha os cotovelos altos, na linha dos ombros.',
			'Use carga leve e priorize controle sobre peso.',
			'Não jogue o tronco para trás nem encolha o trapézio ao puxar.'
		]
	},
	bicep_curl: {
		namePt: 'Rosca Direta com Halteres',
		instructionsPt: [
			'Em pé, segure os halteres ao lado do corpo com palmas para frente.',
			'Flexione os cotovelos subindo os pesos em direção aos ombros.',
			'Contraia no topo e desça com controle.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha os cotovelos fixos ao lado do tronco.',
			'Evite balançar o corpo para ajudar na subida.'
		]
	},
	hammer_curl: {
		namePt: 'Rosca Martelo com Halteres',
		instructionsPt: [
			'Em pé, segure os halteres ao lado do corpo com palmas voltadas uma para a outra.',
			'Suba os halteres mantendo a pegada neutra durante todo o percurso.',
			'Contraia no topo e desça com controle.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha os cotovelos fixos junto ao corpo.',
			'Conserve os punhos alinhados e firmes.',
			'Evite inclinar o tronco para trás ou dar impulso.'
		]
	},
	tricep_pushdown: {
		namePt: 'Tríceps Pulley',
		instructionsPt: [
			'Em pé de frente para a polia alta, segure a barra ou corda.',
			'Trave os cotovelos junto ao tronco.',
			'Empurre para baixo até estender totalmente os braços.',
			'Retorne devagar à posição inicial.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha o tronco ereto e firme.',
			'Apenas os antebraços devem se mover.'
		]
	},
	overhead_tricep_extension: {
		namePt: 'Tríceps Francês acima da Cabeça',
		instructionsPt: [
			'Em pé ou sentado, segure um halter acima da cabeça com as duas mãos.',
			'Desça o halter atrás da cabeça flexionando os cotovelos.',
			'Estenda os braços de volta à posição inicial.',
			'Mantenha os cotovelos próximos à cabeça o tempo todo.',
			'Repita.'
		],
		tipsPt: [
			'Mantenha as costelas fechadas evitando arquear a lombar.',
			'Desça até sentir um bom alongamento no tríceps.',
			'Garanta pegada firme antes de iniciar a descida.'
		]
	},
	ab_wheel_rollout: {
		namePt: 'Roda Abdominal (Ab Wheel / Rollout)',
		instructionsPt: [
			'Ajoelhe-se no chão e segure as alças da roda na largura dos ombros.',
			'Trave forte o abdômen (retroversão pélvica) mantendo a lombar neutra.',
			'Role a roda devagar para frente estendendo o corpo até onde controlar.',
			'Pare antes que o quadril caia ou a lombar arqueie.',
			'Puxe a roda de volta aos joelhos contraindo o abdômen.'
		],
		tipsPt: [
			'Trave o core antes de cada repetição — nunca deixe a lombar ceder.',
			'Aumente a amplitude gradualmente ao longo das semanas.',
			'Se necessário, limite o curso rolando até uma parede.'
		]
	},
	banded_pallof_press: {
		namePt: 'Pallof Press com Elástico',
		instructionsPt: [
			'Prenda um elástico na altura do peito e fique de lado para o ponto de apoio, segurando o elástico no centro do peito.',
			'Afaste-se até criar tensão com joelhos levemente dobrados e quadril/ombros apontando à frente.',
			'Empurre as mãos em linha reta à frente até estender os braços sem deixar o tronco girar.',
			'Segure por um instante mantendo o corpo totalmente imóvel.',
			'Traga as mãos de volta ao peito com controle.',
			'Complete as repetições e repita para o outro lado.'
		],
		tipsPt: [
			'O exercício está em resistir à rotação; use elástico mais leve se o tronco girar.',
			'Mantenha postura alta, costelas fechadas e glúteos levemente contraídos.',
			'Afaste-se um passo ou use elástico mais forte para progredir.'
		]
	},
	reverse_hyperextension: {
		namePt: 'Extensão Lombar / Superman',
		instructionsPt: [
			'Deite-se de bruços com os braços estendidos à frente.',
			'Eleve simultaneamente braços, peito e pernas do chão.',
			'Segure brevemente no topo contraindo glúteos e lombar.',
			'Desça com controle.',
			'Repita.'
		],
		tipsPt: [
			'Contraia os glúteos ao subir para proteger a lombar.',
			'Evite movimentos bruscos ou trancos.'
		]
	},
	hanging_leg_raise: {
		namePt: 'Elevação de Pernas na Barra',
		instructionsPt: [
			'Pendure-se na barra fixa com pegada pronada.',
			'Eleve as pernas à frente até ficarem paralelas ao solo (ou mais alto).',
			'Segure brevemente e desça com controle.',
			'Evite balançar o corpo.',
			'Repita.'
		],
		tipsPt: [
			'Enrole a pelve para cima no topo para recrutar ao máximo o abdômen.',
			'Mantenha os ombros ativos em vez de ficar totalmente solto na barra.',
			'Dobre os joelhos para facilitar se precisar.'
		]
	},
	lying_leg_raise: {
		namePt: 'Elevação de Pernas Deitado',
		instructionsPt: [
			'Deite-se de costas com as pernas esticadas e mãos sob a lombar ou segurando um apoio atrás.',
			'Com pernas juntas e core travado, suba até a vertical (ou até onde sua mobilidade permitir).',
			'Faça uma breve pausa no topo.',
			'Desça as pernas devagar sem deixá-las encostar no chão.',
			'Repita pelo número desejado.'
		],
		tipsPt: [
			'Mantenha a lombar pressionada no chão o tempo todo.',
			'Controle bem a descida sem usar embalo.',
			'Flexione levemente os joelhos se os posteriores limitarem o movimento.'
		]
	},
	captains_chair_knee_raise: {
		namePt: 'Elevação de Joelhos na Paralela',
		instructionsPt: [
			'Posicione-se no apoio com as costas firmes no encosto e antebraços nos suportes.',
			'Deixe as pernas estendidas para baixo.',
			'Contraia o abdômen e eleve os joelhos em direção ao peito.',
			'Segure brevemente no topo e desça devagar.',
			'Repita pelo número planejado.'
		],
		tipsPt: [
			'Evite balançar as pernas para pegar embalo.',
			'Expire ao elevar os joelhos.',
			'Mantenha as costas encostadas no apoio durante toda a série.'
		]
	},
	cable_crunch: {
		namePt: 'Abdominal no Cabo (Ajoelhado)',
		instructionsPt: [
			'Ajoelhe-se em frente ao pulley com a corda na polia alta.',
			'Segure a corda próxima à testa com os cotovelos dobrados.',
			'Enrole a coluna flexionando o tronco e levando os cotovelos em direção às coxas.',
			'Contraia forte o abdômen embaixo.',
			'Retorne à posição inicial com controle e repita.'
		],
		tipsPt: [
			'Não puxe o peso com os braços — mãos ficam fixas junto à cabeça.',
			'Mantenha o quadril parado para o movimento vir da flexão da coluna.',
			'Expire totalmente ao contrair.'
		]
	},
	machine_crunch: {
		namePt: 'Abdominal Máquina',
		instructionsPt: [
			'Sente-se na máquina de abdominal e segure as alças.',
			'Encoste o apoio superior na parte alta do tronco.',
			'Contraia o abdômen curvando o tronco à frente e para baixo.',
			'Esprema no ponto de contração máxima.',
			'Retorne à posição inicial com controle.',
			'Repita pelo número planejado.'
		],
		tipsPt: [
			'Inicie o movimento pelo abdômen, não puxando com os braços.',
			'Expire ao flexionar à frente.',
			'Evite usar embalo balançando o corpo.'
		]
	},
	dead_bug: {
		namePt: 'Dead Bug (Estabilização Core)',
		instructionsPt: [
			'Deite-se de costas com os braços apontados para o teto e joelhos dobrados a 90°.',
			'Estenda o braço direito e a perna esquerda próximos ao chão mantendo a lombar colada ao solo.',
			'Volte à posição inicial.',
			'Repita para o outro lado.',
			'Alterne os lados com controle.'
		],
		tipsPt: [
			'Pressione a lombar contra o chão o tempo inteiro (zero arco).',
			'Execute devagar controlando a respiração.'
		]
	},
	russian_twist: {
		namePt: 'Torção Russa (Russian Twist)',
		instructionsPt: [
			'Sente-se no chão com joelhos dobrados e tronco levemente inclinado atrás.',
			'Una as mãos ou segure um peso na linha do peito.',
			'Gire o tronco para um lado e depois para o outro.',
			'Mantenha o abdômen travado durante toda a série.',
			'Repita.'
		],
		tipsPt: [
			'Gire o tronco inteiro em vez de apenas balançar os braços.',
			'Mantenha o peito aberto e a coluna longa ao rotacionar.',
			'Controle o ritmo em vez de correr nas repetições.'
		]
	},
	hollow_body_hold: {
		namePt: 'Isometria Hollow Body',
		instructionsPt: [
			'Deite-se de costas com braços estendidos acima da cabeça e pernas retas.',
			'Pressione a lombar firmemente contra o chão.',
			'Eleve levemente ombros, cabeça e pernas do solo.',
			'Sustente o formato raso de "canoa" com o core totalmente travado.',
			'Segure pelo tempo prescrito.'
		],
		tipsPt: [
			'A lombar não pode descolar do chão — se sair, suba um pouco mais as pernas.',
			'Recolha levemente o queixo para ajudar na contração superior.',
			'Flexione os joelhos para adaptar a dificuldade se a postura quebrar.'
		]
	},
	plank: {
		namePt: 'Prancha Isométrica',
		instructionsPt: [
			'Apoie os antebraços no chão com os cotovelos alinhados abaixo dos ombros.',
			'Estenda as pernas para trás apoiando-se na ponta dos pés.',
			'Mantenha o corpo em linha reta da cabeça aos calcanhares.',
			'Trave forte abdômen e glúteos.',
			'Segure a posição pelo tempo determinado.',
			'Apoie os joelhos ao encerrar.'
		],
		tipsPt: [
			'Não deixe o quadril cair nem subir demais.',
			'Contraia glúteos e quadríceps junto com o abdômen.'
		]
	},
	treadmill_walk: {
		namePt: 'Caminhada Inclinada na Esteira (Zona 2)',
		instructionsPt: [
			'Inicie a esteira em velocidade baixa, suba e ajuste a inclinação alvo.',
			'Caminhe com passada firme, apoiando do calcanhar à ponta do pé.',
			'Mantenha a postura alta inclinando pelos tornozelos com a subida, sem dobrar a cintura.',
			'Mantenha sempre um pé em contato com a lona — é caminhada, não corrida.',
			'Balance os braços naturalmente ou apoie leve para equilíbrio sem se pendurar.',
			'Sustente pelo tempo planejado e reduza a inclinação ao finalizar.'
		],
		tipsPt: [
			'Escolha uma velocidade em que ainda consiga caminhar sem trotar.',
			'Segurar forte no corrimão remove grande parte do esforço da subida.',
			'A inclinação alta transfere trabalho para glúteos e posteriores — suba a inclinação antes da velocidade.'
		]
	},
	elliptical_cardio: {
		namePt: 'Elíptico / Transport (Zona 2)',
		instructionsPt: [
			'Suba nos pedais um de cada vez segurando no centro fixo até estabilizar e pegue nas alças.',
			'Inicie o movimento mantendo o pé inteiro apoiado na base.',
			'Empurre uma alça enquanto a perna oposta avança de forma coordenada.',
			'Mantenha a postura ereta e core firme sem se debruçar sobre os apoios.',
			'Ajuste resistência e inclinação para manter passada fluida pelo tempo alvo.'
		],
		tipsPt: [
			'Empurre e puxe ativamente as alças para transformar em trabalho de corpo todo.',
			'Mantenha os calcanhares apoiados; ficar na ponta dos pés cansa as panturrilhas e tira os glúteos.',
			'Pedalar para trás em parte da sessão enfatiza mais posteriores e glúteos.'
		]
	},
	stationary_bike: {
		namePt: 'Bicicleta Ergométrica (Zona 2)',
		instructionsPt: [
			'Ajuste a altura do banco para o joelho ficar levemente flexionado no ponto mais baixo da pedalada.',
			'Segure o guidão com pegada relaxada, coluna neutra e ombros baixos.',
			'Empurre um pedal para baixo e à frente concentrando a força nas pernas.',
			'Mantenha cadência contínua e fluida com respiração controlada.',
			'Regule a carga para sustentar a zona alvo pelo tempo prescrito.'
		],
		tipsPt: [
			'Ajuste o banco antes de começar: baixo demais sobrecarrega o joelho; alto demais faz o quadril balançar.',
			'Mantenha ombros e pescoço relaxados sem fazer força excessiva no guidão.',
			'Aumente um pouco a resistência em vez de girar solto e leve demais.'
		]
	},
	dynamic_warmup_mobility: {
		namePt: "Aquecimento Dinâmico & Mobilidade (World's Greatest Stretch)",
		instructionsPt: [
			'Comece em posição de flexão com mãos abaixo dos ombros e corpo alinhado.',
			'Dê um passo largo com um pé ao lado externo da mão correspondente, mantendo a perna de trás esticada.',
			'Mantenha a mão oposta apoiada no chão e afunde o quadril em direção ao solo.',
			'Gire o peito em direção à perna da frente erguendo o braço ao teto e acompanhando com o olhar.',
			'Segure aberto por uma respiração e retorne a mão ao chão.',
			'Volte à posição inicial e repita para o outro lado alternadamente.'
		],
		tipsPt: [
			'Mantenha o joelho de trás fora do chão e a perna ativa para alongar o flexor do quadril.',
			'Rode pela parte alta das costas mantendo o quadril baixo e alinhado.',
			'Movimente-se devagar expirando durante a rotação.'
		]
	},
	shoulder_dislocates_prep: {
		namePt: 'Band Pull Apart / Preparação de Ombros',
		instructionsPt: [
			'Em pé, segure um elástico leve com os dois braços estendidos à frente na linha dos ombros.',
			'Comece com as mãos na largura dos ombros e palmas voltadas para baixo.',
			'Com os braços esticados, puxe o elástico abrindo as mãos para os lados.',
			'Finalize com o elástico tocando o peito e as escápulas bem unidas.',
			'Retorne devagar à posição inicial e repita.'
		],
		tipsPt: [
			'Conduza o movimento pensando nos dedos mínimos para estimular rotação externa.',
			'Use um elástico leve que permita 15–30 repetições limpas de pré-aquecimento.'
		]
	},
	jump_rope_warmup: {
		namePt: 'Corda / Aquecimento Leve',
		instructionsPt: [
			'Segure um pegador em cada mão com a corda atrás do corpo.',
			'Gire a corda acima da cabeça e à frente em arco contínuo.',
			'Salte baixo, apenas o suficiente para a corda passar sob os pés.',
			'Aterrisse suavemente na ponta dos pés com joelhos levemente flexionados.',
			'Mantenha ritmo constante pelo tempo prescrito.'
		],
		tipsPt: [
			'Use os punhos para girar a corda, não os ombros.',
			'Saltos curtos e baixos economizam energia.',
			'Mantenha postura alta e cotovelos próximos às costelas.'
		]
	}
};
