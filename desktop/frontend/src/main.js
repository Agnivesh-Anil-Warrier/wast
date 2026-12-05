
import './style.css';
import './app.css';
import QRCode from 'qrcode';
import { EventsOn } from '../wailsjs/runtime/runtime';
import {
    SelectVideo,
    SelectImage,
    SelectAudioOrVideo,
    SelectOutputFolder,
    GenerateSticker,
    GenerateImageSticker,
    GetVideoPreviewURL,
    ConnectWhatsApp,
    GetWhatsAppStatus,
    SendWhatsAppSticker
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
            <div class="nav-item active"><span>◈</span> Create sticker</div>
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
                    <p class="subtitle">Create a WhatsApp sticker with sound from an image or video.</p>
                </div>
                <div class="version">DESKTOP · BETA</div>
            </header>

            <section class="workspace">
                <div class="editor-column">

                    <div class="section-heading">
                        <span class="step-number">01</span>
                        <div>
                            <h2>Choose creation mode</h2>
                            <p>Select whether your sticker uses an image or video.</p>
                        </div>
                    </div>

                    <div class="settings-card">
                        <div class="field-row">
                            <label for="creation-mode">Sticker type</label>
                            <select id="creation-mode">
                                <option value="video">Video sticker</option>
                                <option value="image">Image sticker</option>
                            </select>
                        </div>
                    </div>

                    <div class="section-heading trim-heading">
                        <span class="step-number">02</span>
                        <div>
                            <h2 id="first-file-heading">Choose your video</h2>
                            <p id="first-file-description">Select a video to use as the animated sticker.</p>
                        </div>
                    </div>

                    <div class="file-card">
                        <div class="file-icon" id="first-file-icon">▶</div>
                        <div class="file-info">
                            <strong id="first-file-name">No video selected</strong>
                            <span id="first-file-path">MP4, MOV, MKV or WebM</span>
                        </div>
                        <button class="secondary-button" id="choose-first">Browse</button>
                    </div>

                    <div id="media-picker-section" style="display:none">
                        <div class="section-heading trim-heading">
                            <span class="step-number">03</span>
                            <div>
                                <h2>Choose audio or video</h2>
                                <p>This file supplies the sound for your image sticker.</p>
                            </div>
                        </div>

                        <div class="file-card">
                            <div class="file-icon">♫</div>
                            <div class="file-info">
                                <strong id="media-name">No audio or video selected</strong>
                                <span id="media-path">MP3, WAV, MP4, MOV and more</span>
                            </div>
                            <button class="secondary-button" id="choose-media">Browse</button>
                        </div>
                    </div>

                    <div class="section-heading trim-heading">
                        <span class="step-number" id="trim-step-number">03</span>
                        <div>
                            <h2>Trim your media</h2>
                            <p id="trim-description">Choose the section to use for the sticker.</p>
                        </div>
                    </div>

                    <div class="settings-card" id="settings-card">
                        <div class="source-video-container">
                            <img id="source-image" alt="Selected source image"
                                style="display:none;max-width:100%;max-height:240px;object-fit:contain;margin:0 auto 12px;">
                            <video id="source-video" controls preload="metadata" style="display:none;width:100%">
                                Your browser does not support video playback.
                            </video>
                            <audio id="source-audio" controls preload="metadata"
                                style="display:none;width:100%">
                                Your browser does not support audio playback.
                            </audio>
                        </div>

                        <div class="timeline-container">
                            <div class="timeline-heading">
                                <strong>Trim timeline</strong>
                                <span>Maximum selection: 10 seconds</span>
                            </div>

                            <div class="range-slider">
                                <input id="trim-start" type="range" min="0" max="10" step="0.1" value="0">
                                <input id="trim-end" type="range" min="0.1" max="10" step="0.1" value="8">
                            </div>

                            <div class="trim-values">
                                <div>
                                    <label for="start-time">Start (seconds)</label>
                                    <input id="start-time" type="number" min="0" step="0.1" value="0">
                                </div>

                                <div>
                                    <label for="duration">Duration (seconds)</label>
                                    <input id="duration" type="number" min="0.1" max="10" step="0.1" value="8">
                                </div>
                            </div>

                            <div class="track-caption">
                                <span>Selected segment</span>
                                <strong id="duration-label">8.0 seconds</strong>
                            </div>
                        </div>
                    </div>

                    <div class="section-heading output-heading">
                        <span class="step-number" id="output-step-number">04</span>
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

                    <p class="privacy-note">Your media is processed locally using FFmpeg.</p>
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
                            <p id="status-message">Select your media and output folder to begin.</p>
                        </div>
                    </div>
                                        <div class="whatsapp-panel">
                        <div class="whatsapp-heading">
                            <div>
                                <div class="eyebrow">WHATSAPP</div>
                                <h2>Send your sticker</h2>
                            </div>
                            <span id="whatsapp-status" class="whatsapp-status">
                                Not connected
                            </span>
                        </div>

                        <button class="secondary-button whatsapp-connect"
                                id="connect-whatsapp">
                            Connect WhatsApp
                        </button>

                        <div id="whatsapp-qr-section" style="display:none">
                            <p id="whatsapp-qr-message">
                                Scan this QR code using WhatsApp.
                            </p>
                            <img id="whatsapp-qr" alt="WhatsApp pairing QR code"
                                 style="display:block;width:220px;max-width:100%;margin:12px auto">
                        </div>

                        <div class="whatsapp-recipient">
                            <label for="whatsapp-phone">Recipient phone number</label>
                            <input id="whatsapp-phone" type="tel"
                                   placeholder="919876543210">
                            <small>Include the country code, without spaces.</small>
                        </div>

                        <button class="generate-button" id="send-whatsapp" disabled>
                            Send audio sticker
                        </button>

                        <p id="whatsapp-message" class="whatsapp-message">
                            Generate a sticker and connect WhatsApp to send it.
                        </p>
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

const byId = (id) => document.getElementById(id);

let generatedResult = null;
let generatedDuration = 0;
let whatsappStatus = 'not-paired';
let whatsappSending = false;

function updateWhatsAppSendButton() {
    byId('send-whatsapp').disabled =
        whatsappStatus !== 'connected' ||
        !generatedResult ||
        whatsappSending;
}

function updateWhatsAppStatus(status) {
    whatsappStatus = status;

    const labels = {
        'not-paired': 'Not paired',
        'connecting': 'Connecting...',
        'waiting-for-qr': 'Waiting for QR',
        'paired': 'Paired',
        'connected': 'Connected',
        'disconnected': 'Disconnected',
        'logged-out': 'Logged out',
        'qr-expired': 'QR expired',
        'closed': 'Closed',
        'unavailable': 'Unavailable',
        'sending': 'Sending...'
    };

    byId('whatsapp-status').textContent =
        labels[status] || status;

    updateWhatsAppSendButton();

    if (status === 'connected') {
        byId('whatsapp-qr-section').style.display = 'none';
    }
}

function setWhatsAppMessage(message, error = false) {
    byId('whatsapp-message').textContent = message;
    byId('whatsapp-message').style.color =
        error ? '#d9534f' : '';
}

// Receive WhatsApp connection events from Go.
EventsOn('whatsapp:status', (status) => {
    updateWhatsAppStatus(status);
});

EventsOn('whatsapp:qr', async (payload) => {
    try {
        const qrDataURL = await QRCode.toDataURL(payload.code, {
            width: 240,
            margin: 2
        });

        byId('whatsapp-qr').src = qrDataURL;
        byId('whatsapp-qr-section').style.display = 'block';
        byId('whatsapp-qr-message').textContent =
            'Open WhatsApp > Linked devices > Link a device, then scan this code.';
    } catch (error) {
        setWhatsAppMessage('Could not render pairing QR code: ' + error, true);
    }
});

EventsOn('whatsapp:error', (message) => {
    setWhatsAppMessage(String(message), true);
});

EventsOn('whatsapp:sent', (message) => {
    setWhatsAppMessage(String(message));
});

// Retrieve the existing connection state.
GetWhatsAppStatus()
    .then(updateWhatsAppStatus)
    .catch((error) => {
        updateWhatsAppStatus('unavailable');
        setWhatsAppMessage(String(error), true);
    });

let selectedMode = 'video';
let selectedFirstFile = '';
let selectedMediaFile = '';
let selectedFolder = '';
let busy = false;
let mediaDuration = 0;
let activeMediaElement = null;

const sourceImage = byId('source-image');
const sourceVideo = byId('source-video');
const sourceAudio = byId('source-audio');

const startRange = byId('trim-start');
const endRange = byId('trim-end');
const startInput = byId('start-time');
const durationInput = byId('duration');

function setStatus(title, message, state = '') {
    byId('status-title').textContent = title;
    byId('status-message').textContent = message;
    byId('status-indicator').className = `status-indicator ${state}`;
}

function getExtension(path) {
    return path.split('.').pop().toLowerCase();
}

function isVideoFile(path) {
    return ['mp4', 'mov', 'mkv', 'webm'].includes(getExtension(path));
}

function resetMediaPreview() {
    sourceVideo.pause();
    sourceAudio.pause();

    sourceVideo.removeAttribute('src');
    sourceAudio.removeAttribute('src');

    sourceVideo.load();
    sourceAudio.load();

    sourceVideo.style.display = 'none';
    sourceAudio.style.display = 'none';
    activeMediaElement = null;
    mediaDuration = 0;
}

function updateTrimDisplay() {
    const start = Number(startRange.value);
    const end = Number(endRange.value);
    const duration = Math.max(0, end - start);

    startInput.value = start.toFixed(1);
    durationInput.value = duration.toFixed(1);

    byId('duration-label').textContent = `${duration.toFixed(1)} seconds`;
}

function updateTimeline(changed) {
    let start = Number(startRange.value);
    let end = Number(endRange.value);

    const maximum = mediaDuration || 10;

    if (changed === 'start') {
        start = Math.max(0, Math.min(start, maximum - 0.1));
        end = Math.max(start + 0.1, Math.min(end, start + 10, maximum));
    } else {
        end = Math.max(0.1, Math.min(end, maximum));
        start = Math.max(0, Math.min(start, end - 0.1, end - 0.1));
        start = Math.max(start, end - 10);
    }

    startRange.value = start;
    endRange.value = end;

    updateTrimDisplay();
}

function seekActiveMedia() {
    if (activeMediaElement && Number.isFinite(activeMediaElement.duration)) {
        activeMediaElement.currentTime = Number(startRange.value);
    }
}

function configureTimeline(duration) {
    mediaDuration = duration;

    if (!Number.isFinite(mediaDuration) || mediaDuration < 0.1) {
        setStatus('Unsupported media', 'Could not determine a usable media duration.', 'error');
        return;
    }

    startRange.min = 0;
    startRange.max = Math.max(0, mediaDuration - 0.1);
    endRange.min = 0.1;
    endRange.max = mediaDuration;

    startRange.value = 0;
    endRange.value = Math.min(8, mediaDuration);

    updateTrimDisplay();

    setStatus(
        'Media ready',
        `Media duration: ${mediaDuration.toFixed(1)} seconds.`
    );
}

function attachMediaPreview(element, previewURL) {
    resetMediaPreview();

    activeMediaElement = element;
    element.style.display = 'block';
    element.src = previewURL;
    element.load();
}

sourceVideo.addEventListener('loadedmetadata', () => {
    if (activeMediaElement !== sourceVideo) return;
    configureTimeline(sourceVideo.duration);
});

sourceAudio.addEventListener('loadedmetadata', () => {
    if (activeMediaElement !== sourceAudio) return;
    configureTimeline(sourceAudio.duration);
});

sourceVideo.addEventListener('error', () => {
    if (activeMediaElement !== sourceVideo) return;
    setStatus('Video preview failed', 'The selected video could not be previewed.', 'error');
});

sourceAudio.addEventListener('error', () => {
    if (activeMediaElement !== sourceAudio) return;
    setStatus('Audio preview failed', 'The selected audio could not be previewed.', 'error');
});

startRange.addEventListener('input', () => {
    updateTimeline('start');
    seekActiveMedia();
});

endRange.addEventListener('input', () => {
    updateTimeline('end');
});

startInput.addEventListener('change', () => {
    let value = Number(startInput.value);

    if (!Number.isFinite(value)) value = 0;

    const maximum = mediaDuration || 10;
    value = Math.max(0, Math.min(value, maximum - 0.1));

    startRange.value = value;
    updateTimeline('start');
    seekActiveMedia();
});

durationInput.addEventListener('change', () => {
    let value = Number(durationInput.value);

    if (!Number.isFinite(value)) value = 0.1;

    value = Math.max(0.1, Math.min(value, 10));

    const maximum = mediaDuration || 10;
    endRange.value = Math.min(
        maximum,
        Number(startRange.value) + value
    );

    if (Number(endRange.value) <= Number(startRange.value)) {
        startRange.value = Math.max(0, maximum - 0.1);
        endRange.value = maximum;
    }

    updateTimeline('end');
});

byId('creation-mode').addEventListener('change', (event) => {
    selectedMode = event.target.value;

    selectedFirstFile = '';
    selectedMediaFile = '';

    resetMediaPreview();
    sourceImage.style.display = 'none';

    byId('media-picker-section').style.display =
        selectedMode === 'image' ? 'block' : 'none';

    if (selectedMode === 'video') {
        byId('first-file-heading').textContent = 'Choose your video';
        byId('first-file-description').textContent =
            'Select a video to use as the animated sticker.';
        byId('first-file-name').textContent = 'No video selected';
        byId('first-file-path').textContent = 'MP4, MOV, MKV or WebM';
        byId('first-file-icon').textContent = '▶';
        byId('trim-description').textContent =
            'Choose the matching section for animation and audio.';
        byId('trim-step-number').textContent = '03';
        byId('output-step-number').textContent = '04';
    } else {
        byId('first-file-heading').textContent = 'Choose your image';
        byId('first-file-description').textContent =
            'Select the still image to use as your sticker.';
        byId('first-file-name').textContent = 'No image selected';
        byId('first-file-path').textContent = 'JPG, JPEG, PNG or WebP';
        byId('first-file-icon').textContent = '▧';
        byId('trim-description').textContent =
            'Choose the section of audio or video to extract sound from.';
        byId('trim-step-number').textContent = '04';
        byId('output-step-number').textContent = '05';
    }

    byId('media-name').textContent = 'No audio or video selected';
    byId('media-path').textContent = 'MP3, WAV, MP4, MOV and more';

    setStatus('Waiting for input', 'Select your media and output folder to begin.');
});

byId('choose-first').addEventListener('click', async () => {
    try {
        const path = selectedMode === 'video'
            ? await SelectVideo()
            : await SelectImage();

        if (!path) return;

        selectedFirstFile = path;

        byId('first-file-name').textContent = path.split(/[\\/]/).pop();
        byId('first-file-path').textContent = path;

        if (selectedMode === 'video') {
            const previewURL = await GetVideoPreviewURL(path);
            sourceImage.style.display = 'none';
            attachMediaPreview(sourceVideo, previewURL);
        } else {
            const previewURL = await GetVideoPreviewURL(path);

            resetMediaPreview();
            sourceImage.src = previewURL;
            sourceImage.style.display = 'block';

            if (selectedMediaFile) {
                const mediaURL = await GetVideoPreviewURL(selectedMediaFile);
                const element = isVideoFile(selectedMediaFile)
                    ? sourceVideo
                    : sourceAudio;

                attachMediaPreview(element, mediaURL);
            }
        }

        setStatus(
            selectedMode === 'video' ? 'Video selected' : 'Image selected',
            selectedMode === 'video'
                ? 'Choose your output folder to continue.'
                : 'Now select the audio or video that will supply the sound.'
        );
    } catch (error) {
        setStatus('Could not select file', String(error), 'error');
        console.error(error);
    }
});

byId('choose-media').addEventListener('click', async () => {
    try {
        const path = await SelectAudioOrVideo();
        if (!path) return;

        selectedMediaFile = path;

        byId('media-name').textContent = path.split(/[\\/]/).pop();
        byId('media-path').textContent = path;

        const previewURL = await GetVideoPreviewURL(path);
        const element = isVideoFile(path) ? sourceVideo : sourceAudio;

        attachMediaPreview(element, previewURL);

        setStatus(
            'Audio/video selected',
            'Choose the section you want to use for your sticker.'
        );
    } catch (error) {
        setStatus('Could not select audio/video', String(error), 'error');
        console.error(error);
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

    const start = Number(startInput.value);
    const duration = Number(durationInput.value);

    if (!selectedFirstFile) {
        setStatus(
            'File required',
            selectedMode === 'video'
                ? 'Choose a video first.'
                : 'Choose an image first.',
            'error'
        );
        return;
    }

    if (selectedMode === 'image' && !selectedMediaFile) {
        setStatus('Audio/video required', 'Choose the audio or video for your image sticker.', 'error');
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
        setStatus('Invalid duration', 'Duration must be greater than 0 and at most 10 seconds.', 'error');
        return;
    }

    if (mediaDuration > 0 && start + duration > mediaDuration + 0.001) {
        setStatus('Trim exceeds media duration', 'Adjust the start time or duration.', 'error');
        return;
    }

    busy = true;
        generatedResult = null;
    updateWhatsAppSendButton();

    const button = byId('generate');
    button.disabled = true;
    byId('generate-label').textContent = 'Generating...';

    byId('preview-stage').innerHTML = `
        <div class="preview-placeholder">
            <div class="loader"></div>
            <strong>Creating your sticker</strong>
            <span>Extracting audio and generating sticker...</span>
        </div>
    `;

    setStatus(
        'Processing media',
        'FFmpeg is generating and verifying your sticker.',
        'working'
    );

    try {
        let result;

        if (selectedMode === 'video') {
            result = await GenerateSticker(
                selectedFirstFile,
                selectedFolder,
                start,
                duration
            );
        } else {
            result = await GenerateImageSticker(
                selectedFirstFile,
                selectedMediaFile,
                selectedFolder,
                start,
                duration
            );
        }

        generatedResult = result;
        generatedDuration = duration;
        updateWhatsAppSendButton();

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
            'Sticker and audio are ready.',
            'success'
        );

        window.alert(
            `Sticker created successfully!\n\nWebP: ${result.stickerPath}\n\nAudio: ${result.audioPath}`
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
byId('connect-whatsapp').addEventListener('click', async () => {
    const button = byId('connect-whatsapp');

    button.disabled = true;
    button.textContent = 'Connecting...';

    updateWhatsAppStatus('connecting');
    setWhatsAppMessage('Starting WhatsApp connection...');

    try {
        await ConnectWhatsApp();

        const status = await GetWhatsAppStatus();
        updateWhatsAppStatus(status);

        if (status === 'not-paired') {
            setWhatsAppMessage('Waiting for the pairing QR code.');
        } else if (status === 'connected') {
            setWhatsAppMessage('WhatsApp is connected.');
        }
    } catch (error) {
        setWhatsAppMessage(String(error), true);
        updateWhatsAppStatus('disconnected');
    } finally {
        button.disabled = false;
        button.textContent = 'Connect WhatsApp';
    }
});

byId('send-whatsapp').addEventListener('click', async () => {
    if (!generatedResult || whatsappSending) return;

    const phone = byId('whatsapp-phone').value.trim();

    if (!/^\+?\d{7,15}$/.test(phone)) {
        setWhatsAppMessage(
            'Enter a valid phone number with country code.',
            true
        );
        return;
    }

    if (whatsappStatus !== 'connected') {
        setWhatsAppMessage('Connect WhatsApp before sending.', true);
        return;
    }

    whatsappSending = true;
    updateWhatsAppSendButton();
    updateWhatsAppStatus('sending');
    setWhatsAppMessage('Sending your audio sticker...');

    try {
        await SendWhatsAppSticker(
            phone,
            generatedResult.stickerPath,
            generatedResult.audioPath,
            generatedDuration
        );

        setWhatsAppMessage('Audio sticker sent successfully!');
    } catch (error) {
        setWhatsAppMessage(String(error), true);
    } finally {
        whatsappSending = false;

        try {
            updateWhatsAppStatus(await GetWhatsAppStatus());
        } catch {
            updateWhatsAppStatus('disconnected');
        }

        updateWhatsAppSendButton();
    }
});

updateTrimDisplay();
