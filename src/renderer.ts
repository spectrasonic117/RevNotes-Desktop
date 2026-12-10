import DOMPurify from 'dompurify';
import Quill from 'quill';
import { Browser, Window } from '@wailsio/runtime';
import * as notes from './bindings/github.com/Revien/RevNotes-Desktop/notes/store';
import { NoteSession } from './note-session';
import 'quill/dist/quill.snow.css';
import '@fontsource/poppins/400.css';
import '@fontsource/poppins/600.css';
import '@fontsource/poppins/700.css';
import './style.css';

function element<T extends HTMLElement>(id: string): T {
    const node = document.getElementById(id);
    if (!node) throw new Error(`Missing element: ${id}`);
    return node as T;
}

const folders = element('folders');
const files = element('file-list');
const title = element<HTMLInputElement>('titulo-nota');
const sidebar = element('sidebar');
const createModal = element('modal');
const renameModal = element('modal-rename');
const deleteModal = element('modal-delete');
const folderInput = element<HTMLInputElement>('folder-name');
const renameInput = element<HTMLInputElement>('folder-new-name');
const pin = element<HTMLInputElement>('always-on-top-toggle');

const quill = new Quill('#editor-container', {
    theme: 'snow',
    modules: {
        toolbar: [
            [{ header: [1, 2, 3, false] }], [{ font: [] }],
            ['bold', 'italic', 'underline', 'strike'], [{ color: [] }, { background: [] }],
            [{ list: 'ordered' }, { list: 'bullet' }], [{ align: [] }],
            [{ indent: '-1' }, { indent: '+1' }], [{ script: 'sub' }, { script: 'super' }],
            ['blockquote', 'code-block'], ['link', 'image', 'video'],
            [{ size: ['small', false, 'large', 'huge'] }],
        ],
    },
});
quill.root.spellcheck = false;

let currentFolder: string | undefined;
let currentNote: NoteSession | undefined;
let folderVersion = 0;
let noteVersion = 0;

function report(error: unknown): void {
    console.error(error);
}

function showEditor(visible: boolean): void {
    element('main').style.display = visible ? 'block' : 'none';
    element('placeholder-message').style.display = visible ? 'none' : 'flex';
}

function closeNote(): void {
    noteVersion++;
    currentNote = undefined;
    showEditor(false);
}

function showModal(modal: HTMLElement): void {
    modal.style.display = 'flex';
    modal.style.justifyContent = 'center';
    modal.style.alignItems = 'center';
}

function control(className: string, label: string, action: () => void): HTMLButtonElement {
    const button = document.createElement('button');
    button.type = 'button';
    button.id = className;
    button.className = className;
    button.textContent = label;
    button.onclick = (event) => { event.stopPropagation(); action(); };
    return button;
}

async function renderFolders(): Promise<void> {
    const names = await notes.ListFolders();
    folders.replaceChildren(...names.map((folder) => {
        const item = document.createElement('li');
        item.textContent = folder;
        item.className = 'folder-item';
        item.onclick = () => { void selectFolder(folder); };
        const controls = document.createElement('div');
        controls.className = 'controls-folders';
        controls.append(
            control('eliminar-folder', '➖', () => confirmDelete(folder)),
            control('editar-folder', '⚙️', () => promptRename(folder)),
        );
        item.append(controls);
        return item;
    }));
}

async function selectFolder(folder: string): Promise<void> {
    currentFolder = folder;
    await renderFiles(folder);
}

async function renderFiles(folder: string): Promise<void> {
    const version = ++folderVersion;
    try {
        const names = await notes.ListFiles(folder);
        if (version !== folderVersion || currentFolder !== folder) return;
        if (!names.length) {
            const empty = document.createElement('p');
            empty.textContent = 'No hay notas en esta carpeta aun.';
            files.replaceChildren(empty);
            return;
        }
        files.replaceChildren(...names.map((filename) => {
            const item = document.createElement('div');
            item.className = 'file-item';
            item.textContent = filename.slice(0, -4);
            item.onclick = () => { void openNote(folder, filename); };
            item.append(control('eliminar-nota', '➖', () => confirmDelete(folder, filename)));
            return item;
        }));
    } catch (error) { report(error); }
}

// Old notes are HTML, not Quill Deltas. Strip active markup before it reaches the bound webview.
function hydrate(content: string): void {
    const safe = DOMPurify.sanitize(content, { ADD_TAGS: ['iframe'], FORBID_TAGS: ['style'] });
    const template = document.createElement('template');
    template.innerHTML = safe;
    for (const video of template.content.querySelectorAll('iframe')) {
        const src = video.getAttribute('src') ?? '';
        if (!video.classList.contains('ql-video') || !/^https?:\/\//i.test(src)) video.remove();
        else {
            video.removeAttribute('srcdoc');
            video.setAttribute('sandbox', 'allow-scripts allow-same-origin allow-presentation');
        }
    }
    // Quill 1's DOM formats match the HTML originally written by Electron.
    quill.root.innerHTML = template.innerHTML;
    quill.update('silent');
    (quill.getModule('history') as { clear(): void }).clear();
}

quill.root.addEventListener('click', (event) => {
    const link = event.target instanceof Element ? event.target.closest('a[href]') : null;
    if (!(link instanceof HTMLAnchorElement)) return;
    event.preventDefault();
    if (['http:', 'https:', 'mailto:', 'tel:'].includes(link.protocol)) void Browser.OpenURL(link.href);
});

async function openNote(folder: string, filename: string): Promise<void> {
    const version = ++noteVersion;
    try {
        await currentNote?.flush();
        const content = await notes.ReadFile(folder, filename);
        if (noteVersion !== version || currentFolder !== folder) return;
        currentNote = new NoteSession(notes, folder, filename);
        title.value = filename.slice(0, -4);
        hydrate(content);
        showEditor(true);
    } catch (error) { report(error); }
}

function autoSave(): void {
    const session = currentNote;
    if (!session) return;
    void session.save(title.value, quill.root.innerHTML).then((renamed) => {
        if (renamed && currentFolder === session.folder) void renderFiles(session.folder);
    }).catch(report);
}

quill.on('text-change', (_delta, _old, source) => { if (source === 'user') autoSave(); });
title.oninput = autoSave;

pin.onchange = () => { void Window.SetAlwaysOnTop(pin.checked).catch(report); };
for (const id of ['toggle-aside', 'toggle-aside-hide']) {
    element(id).onclick = () => sidebar.classList.toggle('hidden');
}

element('create-folder').onclick = () => showModal(createModal);
element('close-modal').onclick = () => { createModal.style.display = 'none'; folderInput.value = ''; };
element('save-folder').onclick = async () => {
    const folder = folderInput.value.trim();
    if (!folder) return;
    try {
        await notes.CreateFolder(folder);
        createModal.style.display = 'none';
        folderInput.value = '';
        await renderFolders();
    } catch (error) { report(error); alert('La carpeta ya existe o no se pudo crear.'); }
};

element('create-note').onclick = async () => {
    const folder = currentFolder;
    if (!folder) return;
    try {
        await notes.CreateFile(folder, 'nueva nota');
        if (currentFolder === folder) await renderFiles(folder);
    } catch (error) { report(error); alert('No se pudo crear la nota.'); }
};

function promptRename(folder: string): void {
    showModal(renameModal);
    renameInput.value = folder;
    element('close-modal-folder-rename').onclick = () => { renameModal.style.display = 'none'; renameInput.value = ''; };
    element('save-folder-rename').onclick = async () => {
        const next = renameInput.value.trim();
        if (!next) return;
        try {
            if (currentNote?.folder === folder) await currentNote.flush();
            await notes.RenameFolder(folder, next);
            if (currentNote?.folder === folder) currentNote.folder = next;
            renameModal.style.display = 'none';
            renameInput.value = '';
            if (currentFolder === folder) await selectFolder(next);
            await renderFolders();
        } catch (error) { report(error); alert('La carpeta ya existe o no se pudo crear.'); }
    };
}

function confirmDelete(folder: string, filename?: string): void {
    showModal(deleteModal);
    element('titulo-variable').textContent = filename
        ? '¿Quieres eliminar eliminar esta nota?'
        : '¿Estás seguro de que quieres eliminar esta carpeta y todo su contenido?';
    element('close-modal-delete-file').onclick = () => { deleteModal.style.display = 'none'; };
    element('delete-file').onclick = async () => {
        try {
            const session = currentNote;
            if (session?.folder === folder) await session.flush();
            if (filename) {
                await notes.DeleteFile(folder, filename);
                closeNote();
                if (currentFolder === folder) await renderFiles(folder);
            } else {
                await notes.DeleteFolder(folder);
                if (currentNote?.folder === folder) closeNote();
                if (currentFolder === folder) {
                    currentFolder = undefined;
                    folderVersion++;
                    files.replaceChildren();
                }
                await renderFolders();
            }
            deleteModal.style.display = 'none';
        } catch (error) {
            report(error);
            alert(filename ? 'Error al eliminar la nota.' : 'Error al eliminar la carpeta.');
        }
    };
}

void renderFolders().catch(report);
