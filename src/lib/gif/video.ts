/** Opens a video for reading frames. It is never added to the page. */
export const openVideo = async (url: string): Promise<HTMLVideoElement> => {
    const video = document.createElement("video");
    video.muted = true;
    video.playsInline = true;
    video.preload = "auto";
    video.src = url;
    await waitFor(video, "loadeddata", "Your browser can't play this video. Try an MP4 or WebM file.");
    if (!video.videoWidth) throw new Error("This file has no picture, only sound.");
    if (!Number.isFinite(video.duration)) {
        // Screen recordings made in a browser don't store their length. Jumping far past the end reveals it.
        video.currentTime = Number.MAX_SAFE_INTEGER;
        const deadline = Date.now() + 10_000;
        while (!Number.isFinite(video.duration)) {
            if (Date.now() > deadline) throw new Error("The length of this video couldn't be read.");
            await new Promise((resolve) => setTimeout(resolve, 50));
        }
    }
    return video;
};

export const seek = async (video: HTMLVideoElement, time: number) => {
    const done = waitFor(video, "seeked", "Part of this video couldn't be read.");
    video.currentTime = time;
    await done;
};

const waitFor = (video: HTMLVideoElement, event: string, message: string) =>
    new Promise<void>((resolve, reject) => {
        const finish = (ok: boolean) => {
            clearTimeout(timer);
            video.removeEventListener(event, succeed);
            video.removeEventListener("error", fail);
            if (ok) resolve();
            else reject(new Error(message));
        };
        const succeed = () => finish(true);
        const fail = () => finish(false);
        const timer = setTimeout(fail, 20_000);
        video.addEventListener(event, succeed);
        video.addEventListener("error", fail);
    });
