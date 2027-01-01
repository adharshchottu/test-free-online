/**
 * Browser-side ID3 reader/writer for MP3 files.
 *
 * Only the tags are ever loaded into memory. Saving stitches a new ID3v2 tag onto a slice of the
 * original file, so the audio itself is copied untouched. Frames the caller didn't change are kept.
 */

export const TEXT_FIELDS = [
    "title", "artist", "album", "albumArtist", "year", "track", "disc", "genre", "composer", "comment", "lyrics",
] as const;
export type TextField = (typeof TEXT_FIELDS)[number];

export interface Picture {
    mime: string;
    data: Uint8Array<ArrayBuffer>;
}

export interface Changes {
    text: Partial<Record<TextField, string>>;
    /** undefined keeps the current pictures, null removes them all */
    cover?: Picture | null;
}

interface Frame {
    id: string;
    flags: number;
    data: Uint8Array<ArrayBuffer>;
}

export interface Mp3Tags {
    file: File;
    fields: Record<TextField, string>;
    cover: Picture | null;
    pictureCount: number;
    /** Things worth telling the user about this file */
    notes: string[];
    version: 3 | 4;
    frames: Frame[];
    id3v1: Uint8Array<ArrayBuffer> | null;
    audioStart: number;
    audioEnd: number;
}

// Index in this list is the ID3v1 genre number
export const GENRES =
    "Blues|Classic Rock|Country|Dance|Disco|Funk|Grunge|Hip-Hop|Jazz|Metal|New Age|Oldies|Other|Pop|R&B|Rap|Reggae|Rock|Techno|Industrial|Alternative|Ska|Death Metal|Pranks|Soundtrack|Euro-Techno|Ambient|Trip-Hop|Vocal|Jazz+Funk|Fusion|Trance|Classical|Instrumental|Acid|House|Game|Sound Clip|Gospel|Noise|Alternative Rock|Bass|Soul|Punk|Space|Meditative|Instrumental Pop|Instrumental Rock|Ethnic|Gothic|Darkwave|Techno-Industrial|Electronic|Pop-Folk|Eurodance|Dream|Southern Rock|Comedy|Cult|Gangsta|Top 40|Christian Rap|Pop/Funk|Jungle|Native American|Cabaret|New Wave|Psychedelic|Rave|Showtunes|Trailer|Lo-Fi|Tribal|Acid Punk|Acid Jazz|Polka|Retro|Musical|Rock & Roll|Hard Rock".split("|");

const TEXT_FRAMES = {
    title: "TIT2",
    artist: "TPE1",
    album: "TALB",
    albumArtist: "TPE2",
    track: "TRCK",
    disc: "TPOS",
    genre: "TCON",
    composer: "TCOM",
} as const;
const YEAR_FRAMES = ["TDRC", "TYER", "TDAT", "TIME"];

// ID3v2.2 used three-letter frame names
const V22_IDS: Record<string, string> = Object.fromEntries(
    ("TT1:TIT1 TT2:TIT2 TT3:TIT3 TP1:TPE1 TP2:TPE2 TP3:TPE3 TP4:TPE4 TAL:TALB TYE:TYER TDA:TDAT TIM:TIME TRK:TRCK " +
        "TPA:TPOS TCO:TCON TCM:TCOM TXT:TEXT TEN:TENC TSS:TSSE TBP:TBPM TCR:TCOP TPB:TPUB TKE:TKEY TLA:TLAN TLE:TLEN " +
        "TOA:TOPE TOR:TORY TRC:TSRC TMT:TMED TFT:TFLT TCP:TCMP TSA:TSOA TSP:TSOP TST:TSOT TS2:TSO2 TSC:TSOC TXX:TXXX " +
        "WXX:WXXX WAF:WOAF WAR:WOAR WAS:WOAS WCM:WCOM WCP:WCOP WPB:WPUB COM:COMM ULT:USLT PIC:APIC UFI:UFID CNT:PCNT " +
        "POP:POPM GEO:GEOB")
        .split(" ")
        .map((pair) => pair.split(":")),
);

type Bytes = Uint8Array<ArrayBuffer>;

const readBytes = async (blob: Blob, start: number, end: number): Promise<Bytes> =>
    new Uint8Array(await blob.slice(start, end).arrayBuffer());

const ascii = (bytes: Uint8Array, start: number, end: number) => String.fromCharCode(...bytes.subarray(start, end));

const uint = (bytes: Uint8Array, at: number, length: number) => {
    let value = 0;
    for (let i = 0; i < length; i++) value = value * 256 + (bytes[at + i] ?? 0);
    return value;
};

// Sizes stored with 7 bits per byte, so they can't be mistaken for an MPEG sync marker
const syncsafe = (bytes: Uint8Array, at: number) =>
    ((bytes[at] & 0x7f) << 21) | ((bytes[at + 1] & 0x7f) << 14) | ((bytes[at + 2] & 0x7f) << 7) | (bytes[at + 3] & 0x7f);

const toSyncsafe = (n: number) => [(n >> 21) & 0x7f, (n >> 14) & 0x7f, (n >> 7) & 0x7f, n & 0x7f];
const toUint32 = (n: number) => [(n >>> 24) & 0xff, (n >>> 16) & 0xff, (n >>> 8) & 0xff, n & 0xff];

const concat = (...parts: ArrayLike<number>[]): Bytes => {
    const result = new Uint8Array(parts.reduce((total, part) => total + part.length, 0));
    let offset = 0;
    for (const part of parts) {
        result.set(part, offset);
        offset += part.length;
    }
    return result;
};

// Undo "unsynchronisation": every FF 00 was originally a plain FF
const resync = (bytes: Bytes): Bytes => {
    const result = new Uint8Array(bytes.length);
    let length = 0;
    for (let i = 0; i < bytes.length; i++) {
        result[length++] = bytes[i];
        if (bytes[i] === 0xff && bytes[i + 1] === 0) i++;
    }
    return result.slice(0, length);
};

/* Text encoding */

const decodeText = (encoding: number, bytes: Uint8Array): string => {
    if (encoding === 1) {
        const bigEndian = bytes[0] === 0xfe && bytes[1] === 0xff;
        return new TextDecoder(bigEndian ? "utf-16be" : "utf-16le").decode(bytes);
    }
    return new TextDecoder(encoding === 2 ? "utf-16be" : encoding === 3 ? "utf-8" : "windows-1252").decode(bytes);
};

const encodeUtf16 = (text: string) => {
    const bytes = [0xff, 0xfe];
    for (let i = 0; i < text.length; i++) {
        const code = text.charCodeAt(i);
        bytes.push(code & 0xff, code >> 8);
    }
    return bytes;
};

const isLatin1 = (text: string) => /^[\n\r\t\x20-\x7e\xa0-\xff]*$/.test(text);
const encodeLatin1 = (text: string) => Array.from(text, (char) => (isLatin1(char) ? char.charCodeAt(0) : 0x3f));

/** Splits a null-terminated string off the front, where UTF-16 uses a two-byte terminator */
const splitTerminated = (encoding: number, bytes: Uint8Array): [Uint8Array, Uint8Array] => {
    const wide = encoding === 1 || encoding === 2;
    const step = wide ? 2 : 1;
    for (let i = 0; i + step <= bytes.length; i += step) {
        if (bytes[i] === 0 && (!wide || bytes[i + 1] === 0)) return [bytes.subarray(0, i), bytes.subarray(i + step)];
    }
    return [bytes, bytes.subarray(bytes.length)];
};

/* Frame contents */

/** Frame content without its optional extra header bytes, or null if it is compressed or encrypted */
const frameContent = (frame: Frame, version: number): Uint8Array | null => {
    const { flags, data } = frame;
    if (version === 4) {
        if (flags & 0x0c) return null;
        return data.subarray((flags & 0x40 ? 1 : 0) + (flags & 0x01 ? 4 : 0));
    }
    if (flags & 0xc0) return null;
    return data.subarray(flags & 0x20 ? 1 : 0);
};

const readText = (content: Uint8Array | null): string => {
    if (!content?.length) return "";
    // v2.4 separates multiple values with nulls
    return decodeText(content[0], content.subarray(1)).replace(/\0+$/, "").split("\0").join("; ");
};

const textFrame = (id: string, text: string): Frame => ({
    id,
    flags: 0,
    data: isLatin1(text) ? concat([0], encodeLatin1(text)) : concat([1], encodeUtf16(text)),
});

/** COMM and USLT share a layout: encoding, language, description, text */
const readLangText = (content: Uint8Array | null) => {
    if (!content || content.length < 4) return null;
    const [description, text] = splitTerminated(content[0], content.subarray(4));
    return {
        language: ascii(content, 1, 4),
        description: decodeText(content[0], description),
        text: decodeText(content[0], text).replace(/\0+$/, ""),
    };
};

const langTextFrame = (id: string, language: string, description: string, text: string): Frame => {
    const lang = /^[\x20-\x7e]{3}$/.test(language) ? language : "eng";
    const latin1 = isLatin1(description + text);
    return {
        id,
        flags: 0,
        data: latin1
            ? concat([0], encodeLatin1(lang), encodeLatin1(description), [0], encodeLatin1(text))
            : concat([1], encodeLatin1(lang), encodeUtf16(description), [0, 0], encodeUtf16(text)),
    };
};

const readPicture = (content: Uint8Array | null) => {
    if (!content?.length) return null;
    const [mimeBytes, rest] = splitTerminated(0, content.subarray(1));
    const [, data] = splitTerminated(content[0], rest.subarray(1));
    const mime = decodeText(0, mimeBytes).toLowerCase();
    if (!data.length || mime === "-->") return null; // "-->" means a link instead of image data
    return { type: rest[0], mime: mime.includes("/") ? mime : `image/${mime || "jpeg"}`, data: new Uint8Array(data) };
};

const pictureFrame = ({ mime, data }: Picture): Frame => ({
    id: "APIC",
    flags: 0,
    data: concat([0], encodeLatin1(mime), [0, 3, 0], data), // type 3 is "front cover"
});

/** The comment or lyrics a player would show: no description first, and never iTunes' internal data */
const findLangText = (frames: Frame[], version: number, id: string) => {
    const candidates = frames
        .filter((frame) => frame.id === id)
        .map((frame) => ({ frame, value: readLangText(frameContent(frame, version)) }))
        .filter(({ value }) => value && !value.description.startsWith("iTun"));
    return candidates.find(({ value }) => !value!.description) ?? candidates[0];
};

const findCover = (frames: Frame[], version: number) => {
    const pictures = frames
        .filter((frame) => frame.id === "APIC")
        .map((frame) => ({ frame, picture: readPicture(frameContent(frame, version)) }))
        .filter(({ picture }) => picture);
    return pictures.find(({ picture }) => picture!.type === 3) ?? pictures[0];
};

/** Turns references such as "(17)", "17" or "(17)Rock" into a genre name */
const genreName = (text: string) => {
    const match = text.match(/^\((\d+)\)(.*)$/) ?? text.match(/^(\d+)()$/);
    return match ? match[2] || GENRES[Number(match[1])] || text : text;
};

/* Tag parsing */

const isFrameId = (bytes: Uint8Array, at: number, length = 4) =>
    at + length <= bytes.length && /^[A-Z0-9]+$/.test(ascii(bytes, at, at + length));

/** Where the next frame would start must be a frame, padding or the end of the tag */
const isBoundary = (body: Uint8Array, at: number) => at === body.length || body[at] === 0 || isFrameId(body, at);

const parseFrames = (body: Bytes, major: number, unsynced: boolean, notes: string[]): Frame[] => {
    const frames: Frame[] = [];
    const old = major === 2;
    const idLength = old ? 3 : 4;
    const headerLength = old ? 6 : 10;
    let dropped = 0;
    let at = 0;

    while (at + headerLength <= body.length && body[at] !== 0) {
        let size = old ? uint(body, at + 3, 3) : major === 4 ? syncsafe(body, at + 4) : uint(body, at + 4, 4);
        const start = at + headerLength;
        if (major === 4) {
            // Old iTunes versions wrote plain sizes into v2.4 tags
            const plain = uint(body, at + 4, 4);
            if (plain !== size && !isBoundary(body, start + size) && isBoundary(body, start + plain)) size = plain;
        }
        if (!isFrameId(body, at, idLength) || start + size > body.length) {
            notes.push("Part of the existing tag is damaged. Tags after that point can't be kept.");
            break;
        }

        let id = ascii(body, at, at + idLength);
        let flags = old ? 0 : body[at + 9];
        let data = body.slice(start, start + size);
        at = start + size;

        if (major === 4 && (unsynced || flags & 0x02)) {
            data = resync(data);
            flags &= ~0x02;
        }
        if (old) {
            if (!V22_IDS[id]) {
                dropped++;
                continue;
            }
            id = V22_IDS[id];
            if (id === "APIC") {
                // v2.2 pictures have a fixed three-letter format where later versions have a MIME type
                const format = ascii(data, 1, 4).toUpperCase();
                const mime = format === "-->" ? format : format === "PNG" ? "image/png" : "image/jpeg";
                data = concat(data.subarray(0, 1), encodeLatin1(mime), [0], data.subarray(4));
            }
        }
        if (data.length) frames.push({ id, flags, data });
    }
    if (dropped) notes.push(`${dropped} uncommon ID3v2.2 tag(s) have no modern equivalent and won't be kept.`);
    return frames;
};

const readId3v1 = (bytes: Uint8Array): Partial<Record<TextField, string>> => {
    const text = (start: number, length: number) =>
        decodeText(0, splitTerminated(0, bytes.subarray(start, start + length))[0]).trim();
    const hasTrack = bytes[125] === 0 && bytes[126] !== 0;
    return {
        title: text(3, 30),
        artist: text(33, 30),
        album: text(63, 30),
        year: text(93, 4),
        comment: text(97, hasTrack ? 28 : 30),
        track: hasTrack ? String(bytes[126]) : "",
        genre: GENRES[bytes[127]] ?? "",
    };
};

const updateId3v1 = (original: Bytes, text: Changes["text"]): Bytes => {
    const bytes = original.slice();
    const put = (value: string | undefined, start: number, length: number) => {
        if (value === undefined) return;
        bytes.fill(0, start, start + length);
        bytes.set(encodeLatin1(value).slice(0, length), start);
    };
    put(text.title, 3, 30);
    put(text.artist, 33, 30);
    put(text.album, 63, 30);
    put(text.year, 93, 4);
    const hasTrack = bytes[125] === 0 && bytes[126] !== 0;
    put(text.comment, 97, hasTrack ? 28 : 30);
    if (text.track !== undefined) {
        const track = parseInt(text.track, 10) || 0;
        bytes[125] = 0;
        bytes[126] = track <= 255 ? track : 0;
    }
    if (text.genre !== undefined) {
        const index = GENRES.findIndex((genre) => genre.toLowerCase() === text.genre!.toLowerCase());
        bytes[127] = index < 0 ? 255 : index;
    }
    return bytes;
};

const hasMpegFrame = (bytes: Uint8Array) => {
    for (let i = 0; i + 3 < bytes.length; i++) {
        if (
            bytes[i] === 0xff &&
            (bytes[i + 1] & 0xe0) === 0xe0 &&
            (bytes[i + 1] & 0x18) !== 0x08 && // reserved MPEG version
            (bytes[i + 1] & 0x06) === 0x02 && // Layer III
            (bytes[i + 2] & 0xf0) !== 0xf0 && // invalid bitrate
            (bytes[i + 2] & 0x0c) !== 0x0c // reserved sample rate
        ) {
            return true;
        }
    }
    return false;
};

export const readMp3 = async (file: File): Promise<Mp3Tags> => {
    const notes: string[] = [];
    const header = await readBytes(file, 0, 12);
    if (["RIFF", "fLaC", "OggS"].includes(ascii(header, 0, 4)) || ascii(header, 4, 8) === "ftyp") {
        throw new Error("This isn't an MP3 file. Only MP3 is supported.");
    }

    let frames: Frame[] = [];
    let major = 3;
    let audioStart = 0;
    if (ascii(header, 0, 3) === "ID3") {
        major = header[3];
        const flags = header[5];
        const size = syncsafe(header, 6);
        if (major < 2 || major > 4) throw new Error(`This file uses an unknown tag version (ID3v2.${major}).`);
        if (10 + size > file.size) throw new Error("This file is incomplete: its tag is longer than the file.");
        if (major === 2 && flags & 0x40) throw new Error("This file uses a compressed ID3v2.2 tag, which isn't supported.");
        audioStart = 10 + size + (major === 4 && flags & 0x10 ? 10 : 0);

        let body = await readBytes(file, 10, 10 + size);
        const unsynced = (flags & 0x80) !== 0;
        if (unsynced && major < 4) body = resync(body);
        if (major > 2 && flags & 0x40) body = body.slice(major === 4 ? syncsafe(body, 0) : 4 + uint(body, 0, 4));
        frames = parseFrames(body, major, unsynced, notes);
    }

    if (!hasMpegFrame(await readBytes(file, audioStart, audioStart + 131072))) {
        throw new Error("No MP3 audio was found in this file.");
    }

    let id3v1: Bytes | null = null;
    let audioEnd = file.size;
    if (file.size - audioStart >= 128) {
        const tail = await readBytes(file, file.size - 128, file.size);
        if (ascii(tail, 0, 3) === "TAG") {
            id3v1 = tail;
            audioEnd -= 128;
        }
    }
    if (ascii(await readBytes(file, Math.max(audioStart, audioEnd - 32), audioEnd), 0, 8) === "APETAGEX") {
        notes.push("This file also has an APE tag, which is left as it is. A few players may show its values instead.");
    }

    const version = major === 4 ? 4 : 3;
    const text = (id: string) => {
        const frame = frames.find((candidate) => candidate.id === id);
        return frame ? readText(frameContent(frame, version)) : "";
    };
    const fields = {
        ...Object.fromEntries(Object.entries(TEXT_FRAMES).map(([field, id]) => [field, text(id)])),
        year: (text("TDRC") || text("TYER")).slice(0, 4),
        comment: findLangText(frames, version, "COMM")?.value?.text ?? "",
        lyrics: findLangText(frames, version, "USLT")?.value?.text ?? "",
    } as Record<TextField, string>;
    fields.genre = genreName(fields.genre);

    if (!frames.length && id3v1) {
        // Only the old tag exists, so carry its values over to the new one
        const old = Object.entries(readId3v1(id3v1)) as [TextField, string][];
        for (const [field, value] of old) fields[field] = value;
        frames = applyText([], 3, Object.fromEntries(old.filter(([, value]) => value)));
    }

    const cover = findCover(frames, version)?.picture;
    return {
        file,
        fields,
        cover: cover ? { mime: cover.mime, data: cover.data } : null,
        pictureCount: frames.filter((frame) => frame.id === "APIC").length,
        notes,
        version,
        frames,
        id3v1,
        audioStart,
        audioEnd,
    };
};

/* Saving */

function applyText(original: Frame[], version: 3 | 4, text: Changes["text"]): Frame[] {
    let frames = original;
    for (const [field, value] of Object.entries(text) as [TextField, string][]) {
        if (field === "comment" || field === "lyrics") {
            const id = field === "comment" ? "COMM" : "USLT";
            const current = findLangText(frames, version, id);
            frames = frames.filter((frame) => frame !== current?.frame);
            if (value) {
                frames.push(langTextFrame(id, current?.value?.language ?? "eng", current?.value?.description ?? "", value));
            }
        } else {
            const ids = field === "year" ? YEAR_FRAMES : [TEXT_FRAMES[field]];
            const id = field === "year" ? (version === 4 ? "TDRC" : "TYER") : ids[0];
            frames = frames.filter((frame) => !ids.includes(frame.id));
            if (value) frames.push(textFrame(id, value));
        }
    }
    return frames;
}

const buildTag = (frames: Frame[], version: 3 | 4): Bytes => {
    if (!frames.length) return new Uint8Array(0);
    const size = version === 4 ? toSyncsafe : toUint32;
    const body = concat(
        ...frames.flatMap(({ id, flags, data }) => [[...encodeLatin1(id), ...size(data.length), 0, flags], data]),
        new Uint8Array(1024), // padding lets other editors change tags without rewriting the file
    );
    if (body.length >= 2 ** 28) throw new Error("The tags are too large. Try a smaller cover image.");
    return concat([0x49, 0x44, 0x33, version, 0, 0], toSyncsafe(body.length), body);
};

/** Returns a new MP3 with the changes applied */
export const writeMp3 = (tags: Mp3Tags, { text, cover }: Changes): Blob => {
    let frames = applyText(tags.frames, tags.version, text);
    if (cover === null) {
        frames = frames.filter((frame) => frame.id !== "APIC");
    } else if (cover) {
        const current = findCover(frames, tags.version)?.frame;
        frames = [...frames.filter((frame) => frame !== current), pictureFrame(cover)];
    }
    const parts: BlobPart[] = [buildTag(frames, tags.version), tags.file.slice(tags.audioStart, tags.audioEnd)];
    if (tags.id3v1) parts.push(updateId3v1(tags.id3v1, text));
    return new Blob(parts, { type: "audio/mpeg" });
};
