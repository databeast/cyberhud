/*
 * video.ts — The display-mode gallery video embedded at the foot of the page.
 *
 * The video is rendered by `make sizzle-reel` (buildtools/sizzlereel) and
 * uploaded to YouTube. Until `id` is set the section is not rendered.
 */

export interface GalleryVideo {
    /** YouTube video ID, e.g. "dQw4w9WgXcQ". Empty hides the section. */
    id: string;
    /** Accessible title for the embedded player. */
    title: string;
}

export const galleryVideo: GalleryVideo = {
    id: 'yTm08X0sgOs',
    title: 'CyberHUD display mode gallery',
};
