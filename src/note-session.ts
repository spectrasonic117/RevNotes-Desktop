export interface NoteStorage {
    SaveFile(folder: string, current: string, next: string, html: string): Promise<void>;
}

// An editing session owns its current filename, including while a rename is in flight.
export class NoteSession {
    private pending: Promise<unknown> = Promise.resolve();

    constructor(private readonly storage: NoteStorage, public folder: string, public filename: string) {}

    save(title: string, html: string): Promise<boolean> {
        const next = `${title}.txt`;
        const saved = this.pending.then(async () => {
            const renamed = next !== this.filename;
            await this.storage.SaveFile(this.folder, this.filename, next, html);
            this.filename = next;
            return renamed;
        });
        this.pending = saved.catch(() => undefined);
        return saved;
    }

    async flush(): Promise<void> {
        // An input event may have queued another write while an earlier write settled.
        let current: Promise<unknown>;
        do {
            current = this.pending;
            await current;
        } while (this.pending !== current);
    }
}
