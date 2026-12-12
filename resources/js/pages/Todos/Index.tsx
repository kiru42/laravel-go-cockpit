import TodoCard, { NewTodo, type Tone } from '@/components/TodoCard';
import { dayTitle } from '@/lib/dates';
import { t as tr } from '@/lib/i18n';
import AppLayout, { Section } from '@/layouts/AppLayout';
import type { Folder, Move, Todo } from '@/types/brain';

interface Props {
    today: string;
    overdue: Todo[];
    todayTodos: Todo[];
    upcoming: Todo[];
    undated: number;
    folders: Folder[];
    moves: Move[];
}

export default function TodosIndex({ today, overdue, todayTodos, upcoming, undated, folders, moves }: Props) {
    return (
        <AppLayout title={tr('Todos')} eyebrow={dayTitle(today)}>
            <NewTodo folders={folders} />
            <p className="mb-8 flex flex-wrap gap-x-5 gap-y-1 border-y border-line py-2 text-[13px] text-muted">
                <span>
                    <b className="text-ink tabular-nums">{overdue.length}</b> {tr('en retard')}
                </span>
                <span>
                    <b className="text-ink tabular-nums">{todayTodos.length}</b> {tr("aujourd'hui")}
                </span>
                <span>
                    <b className="text-ink tabular-nums">{upcoming.length}</b> {tr('à venir')}
                </span>
                <span>
                    <b className="text-ink tabular-nums">{undated}</b> {tr('sans échéance')}
                </span>
            </p>

            <Section n={1} title={tr('En retard')} count={overdue.length}>
                <TodoList todos={overdue} tone="late" moves={moves} today={today} empty={tr('Rien en retard.')} />
            </Section>
            <Section n={2} title={tr("Aujourd'hui")} count={todayTodos.length}>
                <TodoList
                    todos={todayTodos}
                    tone="today"
                    moves={moves}
                    today={today}
                    empty={tr("Rien de prévu aujourd'hui.")}
                />
            </Section>
            <Section n={3} title={tr('À venir')} count={upcoming.length}>
                <TodoList todos={upcoming} tone="next" moves={moves} today={today} empty={tr('Rien à venir.')} />
            </Section>
        </AppLayout>
    );
}

function TodoList({
    todos,
    tone,
    empty,
    moves,
    today,
}: {
    todos: Todo[];
    tone: Tone;
    empty: string;
    moves: Move[];
    today: string;
}) {
    if (todos.length === 0) {
        return <p className="text-[14.5px] text-muted">{empty}</p>;
    }

    return (
        <ul className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
            {todos.map((t) => (
                <TodoCard key={t.id} todo={t} tone={tone} moves={moves} today={today} />
            ))}
        </ul>
    );
}
