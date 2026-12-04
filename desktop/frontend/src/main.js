
import './style.css';
import './app.css';

import {
    SelectVideo,
    SelectOutputFolder,
    GenerateSticker
} from '../wailsjs/go/main/App';

const app = document.querySelector('#app');

app.innerHTML = `
    <div class="shell">
        <aside class="sidebar">
            <div class="brand">
                <div class="brand-icon">AS</div>
                <div>
                    <div class="brand-name">AudioSticker</div>
                    <div class="brand-subtitle">STUDIO</div>
                </div>
            </div>

            <div class="side-section">WORKSPACE</div>
            <div class="nav-item active">
                <span>◈</span> Create sticker
            </div>
            <div class="nav-item muted">
                <span>↗</span> WhatsApp
                <small>Coming next</small>
            </div>

            <div class="sidebar-bottom">
                <div class="status-dot"></div>
                <div>
                    <strong>Local processing</strong>
                    <span>Your media stays on this PC</span>
                </div>
            </div>
        </aside>

        <main class="main">
            <header class="topbar">
                <div>
                    <div class="eyebrow">CREATOR WORKSPACE</div>
                    <h1>Create audio sticker</h1>
                    <p class="subtitle">Turn a short video into an animated WhatsApp sticker with sound.</p>
                </div>
                <div class="version">DESKTOP · BETA</div>
            </header>

            <section class="workspace">
                <div class="editor-column">
                    <div class="section-heading">
                        <span class="step-number">01</span>
                        <div>
                            <h2>Choose your video</h2>
                            <p>Select an MP4 to use as the animated sticker.</p>
                        </div>
                    </div>

                    <div class="file-card">
                        <div class="file-icon">▶</div>
                        <div class="file-info">
                            <strong id="video-name">No video selected</strong>
                            <span id="video-path">MP4, MOV or MKV</span>
                        </div>
                        <button class="secondary-button" id="choose-video">Browse</button>
                    </div>

                    <div class="section-heading trim-heading">
                        <span class="step-number">02</span>
                        <div>
                            <h2>Trim your clip</h2>
                            <p>Choose the matching section for animation and audio.</p>
                        </div>
                    </div>

                    <div class="settings-card">
                        <div class="field-row">
                            <label for="start-time">Start time <span>SECONDS</span></label>
                            <input id="start-time" type="number" min="0" step="0.1" value="0">
                        </div>
                        <div class="field-row">
                            <label for="duration">Duration <span>MAX 10 SECONDS</span></label>
                            <input id="duration" type="number" min="0.1" max="10" step="0.1" value="8">
                        </div>
                        <div class="duration-track">
                            <div class="track-fill"></div>
                        </div>
                        <div class="track-caption">
                            <span>Selected clip</span>
                            <strong id="duration-label">8.0 seconds</strong>
                        </div>
                    </div>

                    <div class="section-heading output-heading">
                        <span class="step-number">03</span>
                        <div>
                            <h2>Output location</h2>
                            <p>Choose where the generated files should be saved.</p>
                        </div>
                    </div>

                    <div class="file-card output-card">
                        <div class="file-icon folder-icon">▰</div>
                        <div class="file-info">
                            <strong id="folder-name">No folder selected</strong>
                            <span id="folder-path">Choose an output directory</span>
                        </div>
                        <button class="secondary-button" id="choose-folder">Browse</button>
                    </div>

                    <button class="generate-button" id="generate">
                        <span>✦</span>
                        <span id="generate-label">Generate audio sticker</span>
                        <span class="button-arrow">→</span>
                    </button>

                    <p class="privacy-note">Your video is processed locally using FFmpeg.</p>
                </div>

                <aside class="preview-column">
                    <div class="preview-header">
                        <div>
                            <div class="eyebrow">OUTPUT PREVIEW</div>
                            <h2>Your sticker</h2>
                        </div>
                        <span class="preview-badge">WEBP + OGG</span>
                    </div>

                    <div class="preview-stage" id="preview-stage">
                        <div class="preview-placeholder">
                            <div class="preview-symbol">▶</div>
                            <strong>Ready when you are</strong>
                            <span>Your generated sticker will appear here.</span>
                        </div>
                    </div>

                    <div class="output-specs">
                        <div><span>Format</span><strong>Animated WebP</strong></div>
                        <div><span>Audio</span><strong>OGG / Opus</strong></div>
                        <div><span>Frame rate</span><strong>12 FPS</strong></div>
                        <div><span>Resolution</span><strong>512 × 512</strong></div>
                        <div><span>Target size</span><strong>Under 500 KB</strong></div>
                    </div>

                    <div class="status-card" id="status-card">
                        <div class="status-indicator" id="status-indicator"></div>
                        <div>
                            <strong id="status-title">Waiting for input</strong>
                            <p id="status-message">Select a video and output folder to begin.</p>
                        </div>
                    </div>
                </aside>
            </section>

            <footer class="footer">
                <span>AudioSticker Studio</span>
                <span>Made for your WhatsApp workflow</span>
            </footer>
        </main>
    </div>
`;

let selectedVideo = '';
let selectedFolder = '';
let busy = false;

const byId = (id) => document.getElementById(id);

function setStatus(title, message, state = '') {
    byId('status-title').textContent = title;
    byId('status-message').textContent = message;
    byId('status-indicator').className = `status-indicator ${state}`;
}

function updateDurationLabel() {
    const duration = Number(byId('duration').value);
    const safeDuration = Number.isFinite(duration) ? duration : 0;
    byId('duration-label').textContent = `${safeDuration.toFixed(1)} seconds`;
}

byId('duration').addEventListener('input', updateDurationLabel);

byId('choose-video').addEventListener('click', async () => {
    try {
        const path = await SelectVideo();
        if (!path) return;

        selectedVideo = path;
        byId('video-name').textContent = path.split(/[\\/]/).pop();
        byId('video-path').textContent = path;
        setStatus('Video selected', 'Now choose your output folder.');
    } catch (error) {
        setStatus('Could not select video', String(error), 'error');
    }
});

byId('choose-folder').addEventListener('click', async () => {
    try {
        const path = await SelectOutputFolder();
        if (!path) return;

        selectedFolder = path;
        byId('folder-name').textContent = path.split(/[\\/]/).pop() || path;
        byId('folder-path').textContent = path;
        setStatus('Output folder selected', 'Your workspace is ready.');
    } catch (error) {
        setStatus('Could not select folder', String(error), 'error');
    }
});

byId('generate').addEventListener('click', async () => {
    if (busy) return;

    const start = Number(byId('start-time').value);
    const duration = Number(byId('duration').value);

    if (!selectedVideo) {
        setStatus('Video required', 'Choose an MP4 video first.', 'error');
        return;
    }

    if (!selectedFolder) {
        setStatus('Output folder required', 'Choose where to save your sticker.', 'error');
        return;
    }

    if (!Number.isFinite(start) || start < 0) {
        setStatus('Invalid start time', 'Enter a non-negative start time.', 'error');
        return;
    }

    if (!Number.isFinite(duration) || duration <= 0 || duration > 10) {
        setStatus('Invalid duration', 'Duration must be between 0 and 10 seconds.', 'error');
        return;
    }

    busy = true;
    const button = byId('generate');
    button.disabled = true;
    byId('generate-label').textContent = 'Generating...';
    byId('preview-stage').innerHTML = `
        <div class="preview-placeholder">
            <div class="loader"></div>
            <strong>Creating your sticker</strong>
            <span>Extracting audio and animation...</span>
        </div>
    `;
    setStatus('Processing media', 'FFmpeg is generating and verifying your sticker.', 'working');

    try {
        const result = await GenerateSticker(
    selectedVideo,
    selectedFolder,
    start,
    duration
);

byId('preview-stage').innerHTML = `
    <div class="generated-preview">
        <img
            class="sticker-preview"
            src="${result.stickerDataURL}"
            alt="Generated animated WhatsApp sticker"
        >

        <div class="audio-preview">
            <strong>Sticker audio</strong>
            <audio controls preload="metadata" src="${result.audioDataURL}">
                Your browser does not support audio playback.
            </audio>
        </div>
    </div>
`;

setStatus(
    'Generation complete',
    'Animated sticker and audio are ready.',
    'success'
);

window.alert(
    `Sticker created successfully!\\n\\nWebP: ${result.stickerPath}\\n\\nAudio: ${result.audioPath}`
);
    } catch (error) {
        byId('preview-stage').innerHTML = `
            <div class="preview-placeholder">
                <div class="preview-symbol error-symbol">!</div>
                <strong>Generation failed</strong>
                <span>Check the status message for details.</span>
            </div>
        `;
        setStatus('Generation failed', String(error), 'error');
        console.error(error);
    } finally {
        busy = false;
        button.disabled = false;
        byId('generate-label').textContent = 'Generate audio sticker';
    }
});

updateDurationLabel();
