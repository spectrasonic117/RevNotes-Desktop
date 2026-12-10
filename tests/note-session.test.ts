import { expect, test } from 'bun:test';
import { NoteSession, type NoteStorage } from '../src/note-session';

function fixture() {
    const files = new Map([['Work/old.txt', '<p>old</p>']]);
    const operations: string[] = [];
    const store: NoteStorage = {
        async SaveFile(folder, current, next, html) {
            operations.push(`${folder}/${current} → ${next}`);
            const from = `${folder}/${current}`;
            const to = `${folder}/${next}`;
            if (!files.has(from) || (from !== to && files.has(to))) throw new Error('cannot rename');
            await Promise.resolve();
            files.delete(from);
            files.set(to, html);
        },
    };
    return { files, operations, session: new NoteSession(store, 'Work', 'old.txt') };
}

test('rapid title edits and rich-text autosaves follow the previous saved filename', async () => {
    const { files, operations, session } = fixture();
    await Promise.all([
        session.save('n', '<p>old</p>'),
        session.save('new', '<p><strong>¡Hola!</strong></p>'),
        session.save('new', '<p><strong>¡Hola!</strong> 📝</p>'),
    ]);
    expect(operations).toEqual(['Work/old.txt → n.txt', 'Work/n.txt → new.txt', 'Work/new.txt → new.txt']);
    expect([...files]).toEqual([['Work/new.txt', '<p><strong>¡Hola!</strong> 📝</p>']]);
});

test('a rejected duplicate consumes no pending edits and leaves both files intact', async () => {
    const { files, operations, session } = fixture();
    files.set('Work/duplicate.txt', 'do not replace');
    await expect(session.save('duplicate', 'discard this')).rejects.toThrow('cannot rename');
    expect([...files]).toEqual([['Work/old.txt', '<p>old</p>'], ['Work/duplicate.txt', 'do not replace']]);
    await session.save('recovered', '<p>new edit</p>');
    expect(operations).toEqual(['Work/old.txt → duplicate.txt', 'Work/old.txt → recovered.txt']);
    expect([...files]).toEqual([['Work/duplicate.txt', 'do not replace'], ['Work/recovered.txt', '<p>new edit</p>']]);
});
