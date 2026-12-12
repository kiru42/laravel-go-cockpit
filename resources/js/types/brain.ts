export interface Todo {
    text: string;
    due: string;
    dueLabel: string;
    estLabel: string;
    goal: string;
    folder: string;
    folderTitle: string;
    file: string;
    id: string;
    hash: string;
    est?: string;
    plan: string;
    doing: boolean;
    repeat: string;
}

export interface Folder {
    path: string;
    kind: 'area' | 'project';
    title: string;
    summary: string;
    status: string;
    open: number;
}

export interface Move {
    label: string;
    day: string;
    short: string;
}

export interface Routine {
    id: string;
    hash: string;
    text: string;
    name: string;
    cadence: string;
    part: string;
    estLabel: string;
    folder: string;
    folderTitle: string;
    dueToday: boolean;
    doneToday: boolean;
    skipped: boolean;
    streak: number;
    unit: string;
    grace: boolean;
    progress: { count: number; target: number } | null;
}

export interface Load {
    day: string;
    own: number;
    todos: number;
    routines: number;
    late: number;
    lateCount: number;
    busy: number;
    total: number;
    cap: number;
    left: number;
    level: 'ok' | 'high' | 'over';
    noEst: number;
    phrase: string;
    figure: string;
    items: Todo[] | null;
    routineItems: Routine[] | null;
}

export interface ListItem {
    n: number;
    text: string;
    done: boolean;
    cost: number | null;
    karma: number | null;
    horizon: string;
    price: number | null;
}

export interface List {
    name: string;
    file: string;
    rewards: boolean;
    items: ListItem[];
}
