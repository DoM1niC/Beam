// This file communicates with Go backend through window.backend object
// which is injected by the Go webview

let currentTab = 'store';
let currentFilter = null;
let storeApps = [];
let libraryApps = [];
let activeDownloads = new Map();
let serverOnline = false;
let bandwidthLimitLoaded = false;
let currentContextAppId = null;
let currentLanguage = 'de'; // Default language

// Define onDownloadProgress IMMEDIATELY at the top of the file
// This must be available before any Go code tries to call it
window.onDownloadProgress = function(progress) {
    try {
        console.log('=== onDownloadProgress CALLED ===');
        console.log('Type of progress:', typeof progress);
        console.log('Raw progress object:', progress);
        console.log('Progress keys:', Object.keys(progress || {}));
        console.log('app_id:', progress?.app_id);
        console.log('percentage:', progress?.percentage);

        if (!progress || !progress.app_id) {
            console.error('Invalid progress data - missing app_id!');
            return;
        }

        // Ensure all fields have default values
        if (!progress.percentage) progress.percentage = 0;
        if (!progress.speed) progress.speed = 0;
        if (!progress.downloaded_bytes) progress.downloaded_bytes = 0;
        if (!progress.completed_files) progress.completed_files = 0;
        if (!progress.status) progress.status = 'downloading';

        console.log('About to set in activeDownloads map...');
        console.log('Current map size BEFORE:', activeDownloads.size);
        activeDownloads.set(progress.app_id, progress);
        console.log('Current map size AFTER:', activeDownloads.size);
        console.log('Map contents:', Array.from(activeDownloads.entries()));

        console.log('Calling updateDownloadsView...');
        updateDownloadsView();

        // If download complete, refresh library
        if (progress.status === 'completed' || progress.percentage >= 100) {
            console.log('Download completed!');
            setTimeout(() => {
                activeDownloads.delete(progress.app_id);
                updateDownloadsView();
                loadLibrary();
                showToast(`${progress.app_name || progress.app_id} ${progress.is_update ? 'aktualisiert' : 'installiert'}`, 'success');
            }, 2000);
        }
    } catch (error) {
        console.error('Error in onDownloadProgress:', error);
        console.error('Error stack:', error.stack);
    }
};

console.log('=== onDownloadProgress defined at top level ===');

// Translation dictionary
const translations = {
    de: {
        // Header
        'connecting': 'Verbinde...',
        'server_online': 'Server Online',
        'server_offline': 'Server Offline',
        'search_placeholder': 'Spiele und Apps durchsuchen...',
        'check_updates': 'Nach Updates suchen',
        'settings': 'Einstellungen',

        // Tabs
        'tab_store': 'Store',
        'tab_library': 'Bibliothek',
        'tab_downloads': 'Downloads',

        // Filters
        'all_types': 'Alle Typen',
        'games': 'Spiele',
        'applications': 'Anwendungen',
        'featured': 'Empfohlen',
        'new_releases': 'Neuerscheinungen',
        'recently_updated': 'Kürzlich aktualisiert',

        // Types
        'game': 'Spiel',
        'app': 'App',

        // Buttons
        'play': 'Spielen',
        'install': 'Installieren',
        'update': 'Aktualisieren',
        'launch': 'Starten',
        'uninstall': 'Deinstallieren',
        'verify': 'Überprüfen',
        'back': 'Zurück',
        'cancel': 'Abbrechen',
        'confirm': 'Bestätigen',

        // Details
        'developer': 'Entwickler',
        'publisher': 'Herausgeber',
        'released': 'Veröffentlicht',
        'size': 'Größe',
        'version': 'Version',
        'unknown': 'Unbekannt',
        'no_description': 'Keine Beschreibung verfügbar',

        // Downloads
        'download_speed': 'Download-Geschwindigkeit',
        'unlimited': 'Unbegrenzt',
        'no_limit': 'Keine Begrenzung',
        'files': 'Dateien',
        'speed': 'Geschwindigkeit',
        'remaining': 'Verbleibend',
        'pause': 'Pausieren',
        'resume': 'Fortsetzen',
        'preparing': 'Vorbereitung...',
        'new': 'NEU',
        'update_badge': 'UPDATE',

        // Messages
        'no_active_downloads': 'Keine aktiven Downloads',
        'downloads_appear_here': 'Downloads erscheinen hier, wenn Sie Apps installieren oder aktualisieren',
        'library_empty': 'Ihre Bibliothek ist leer',
        'browse_store_msg': 'Durchsuchen Sie den Store, um Spiele und Apps zu installieren',
        'browse_store': 'Store durchsuchen',

        // Toasts
        'installation_started': 'Installation gestartet! Prüfen Sie den Downloads-Tab.',
        'update_started': 'Update gestartet! Prüfen Sie den Downloads-Tab.',
        'app_launched': 'Anwendung gestartet',
        'update_available': 'Update verfügbar',
        'latest_version': 'Sie haben die neueste Version',
        'uninstalled': 'App erfolgreich deinstalliert',
        'shortcut_created': 'Desktop-Verknüpfung erstellt',
        'files_valid': 'Alle Dateien sind gültig!',
        'repair_started': 'Reparatur gestartet!',
        'download_cancelled': 'Download abgebrochen',
        'bandwidth_updated': 'Bandbreitenlimit aktualisiert',

        // Errors
        'server_offline_error': 'Server ist offline. Apps können nicht installiert werden.',
        'failed': 'FEHLGESCHLAGEN',
        'download_failed': 'Download fehlgeschlagen',
        'dismiss': 'Schließen',
        'failed_load_details': 'Fehler beim Laden der App-Details',
        'failed_install': 'Fehler beim Starten der Installation',
        'failed_launch': 'Fehler beim Starten',
        'failed_updates': 'Fehler beim Prüfen auf Updates',
        'failed_uninstall': 'Fehler beim Deinstallieren',
        'failed_shortcut': 'Fehler beim Erstellen der Verknüpfung',
        'failed_verify': 'Überprüfung fehlgeschlagen',
        'failed_cancel': 'Fehler beim Abbrechen',
        'failed_pause': 'Fehler beim Pausieren',
        'failed_resume': 'Fehler beim Fortsetzen',
        'failed_bandwidth': 'Fehler beim Setzen des Bandbreitenlimits',

        // Confirmations
        'confirm_uninstall': 'Möchten Sie diese App wirklich deinstallieren? Alle lokalen Daten werden entfernt.',
        'confirm_uninstall_title': 'Deinstallation bestätigen',
        'confirm_cancel_download': 'Möchten Sie den Download wirklich abbrechen? Bereits heruntergeladene Dateien werden gelöscht.',
        'confirm_cancel_title': 'Download abbrechen',
        'confirm_repair': 'Beschädigte Dateien gefunden. Jetzt reparieren?',
        'confirm_repair_title': 'Überprüfung fehlgeschlagen',

        // Context menu
        'ctx_launch': 'Starten',
        'ctx_launch_params': 'Mit Parametern starten...',
        'ctx_shortcut': 'Verknüpfung erstellen',
        'ctx_verify': 'Inhalt überprüfen',
        'ctx_uninstall': 'Deinstallieren',

        // Settings
        'settings_title': 'Einstellungen',
        'language': 'Sprache',
        'german': 'Deutsch',
        'english': 'English',
    },
    en: {
        // Header
        'connecting': 'Connecting...',
        'server_online': 'Server Online',
        'server_offline': 'Server Offline',
        'search_placeholder': 'Search games and apps...',
        'check_updates': 'Check for updates',
        'settings': 'Settings',

        // Tabs
        'tab_store': 'Store',
        'tab_library': 'Library',
        'tab_downloads': 'Downloads',

        // Filters
        'all_types': 'All Types',
        'games': 'Games',
        'applications': 'Applications',
        'featured': 'Featured',
        'new_releases': 'New Releases',
        'recently_updated': 'Recently Updated',

        // Types
        'game': 'Game',
        'app': 'App',

        // Buttons
        'play': 'Play',
        'install': 'Install',
        'update': 'Update',
        'launch': 'Launch',
        'uninstall': 'Uninstall',
        'verify': 'Verify',
        'back': 'Back',
        'cancel': 'Cancel',
        'confirm': 'Confirm',

        // Details
        'developer': 'Developer',
        'publisher': 'Publisher',
        'released': 'Released',
        'size': 'Size',
        'version': 'Version',
        'unknown': 'Unknown',
        'no_description': 'No description available',

        // Downloads
        'download_speed': 'Download Speed',
        'unlimited': 'Unlimited',
        'no_limit': 'No Limit',
        'files': 'Files',
        'speed': 'Speed',
        'remaining': 'Remaining',
        'pause': 'Pause',
        'resume': 'Resume',
        'preparing': 'Preparing...',
        'new': 'NEW',
        'update_badge': 'UPDATE',

        // Messages
        'no_active_downloads': 'No active downloads',
        'downloads_appear_here': 'Downloads will appear here when you install or update apps',
        'library_empty': 'Your library is empty',
        'browse_store_msg': 'Browse the store to install games and apps',
        'browse_store': 'Browse Store',

        // Toasts
        'installation_started': 'Installation started! Check Downloads tab.',
        'update_started': 'Update started! Check Downloads tab.',
        'app_launched': 'Application launched',
        'update_available': 'Update available',
        'latest_version': 'You have the latest version',
        'uninstalled': 'App uninstalled successfully',
        'shortcut_created': 'Desktop shortcut created',
        'files_valid': 'All files are valid!',
        'repair_started': 'Repair started!',
        'download_cancelled': 'Download cancelled',
        'bandwidth_updated': 'Bandwidth limit updated',

        // Errors
        'server_offline_error': 'Server is offline. Cannot install apps.',
        'failed': 'FAILED',
        'download_failed': 'Download failed',
        'dismiss': 'Dismiss',
        'failed_load_details': 'Failed to load app details',
        'failed_install': 'Failed to start installation',
        'failed_launch': 'Failed to launch',
        'failed_updates': 'Failed to check for updates',
        'failed_uninstall': 'Failed to uninstall',
        'failed_shortcut': 'Failed to create shortcut',
        'failed_verify': 'Verification failed',
        'failed_cancel': 'Failed to cancel',
        'failed_pause': 'Failed to pause',
        'failed_resume': 'Failed to resume',
        'failed_bandwidth': 'Failed to set bandwidth limit',

        // Confirmations
        'confirm_uninstall': 'Are you sure you want to uninstall this app? All local data will be removed.',
        'confirm_uninstall_title': 'Confirm Uninstall',
        'confirm_cancel_download': 'Do you really want to cancel the download? Already downloaded files will be deleted.',
        'confirm_cancel_title': 'Cancel Download',
        'confirm_repair': 'Corrupted files found. Repair now?',
        'confirm_repair_title': 'Verification Failed',

        // Context menu
        'ctx_launch': 'Launch',
        'ctx_launch_params': 'Launch with parameters...',
        'ctx_shortcut': 'Create shortcut',
        'ctx_verify': 'Verify content',
        'ctx_uninstall': 'Uninstall',

        // Settings
        'settings_title': 'Settings',
        'language': 'Language',
        'german': 'Deutsch',
        'english': 'English',
    }
};

// Translation helper
function t(key) {
    return translations[currentLanguage][key] || key;
}

// Helper function to get full image URL
function getImageUrl(path) {
    if (!path) return 'https://via.placeholder.com/300x400?text=No+Image';

    // If already a full URL, return as is
    if (path.startsWith('http://') || path.startsWith('https://')) {
        return path;
    }

    // Otherwise, prepend server URL
    return window.serverURL + path;
}

// Poll for download progress
async function pollDownloadProgress() {
    try {
        const result = await callBackend('getDownloadProgress', {});
        if (result && Array.isArray(result)) {
            // Use requestAnimationFrame for better performance
            requestAnimationFrame(() => {
                // Limit to 10 active downloads to prevent memory issues
                result.slice(0, 10).forEach(progress => {
                    if (progress && progress.app_id) {
                        activeDownloads.set(progress.app_id, progress);

                        // Remove completed downloads immediately
                        if (progress.status === 'completed' || progress.percentage >= 100) {
                            setTimeout(() => {
                                activeDownloads.delete(progress.app_id);
                                updateDownloadsView();
                                loadLibrary();
                                showToast(`${progress.app_name || progress.app_id} ${progress.is_update ? t('update_badge') : t('installed')}`, 'success');
                            }, 1000);
                        }
                    }
                });

                // Remove downloads no longer in backend
                const backendIds = new Set(result.map(p => p.app_id));
                for (const [id] of activeDownloads) {
                    if (!backendIds.has(id)) {
                        activeDownloads.delete(id);
                    }
                }

                updateDownloadsView();
            });
        }
    } catch (error) {
        console.error('Failed to poll download progress:', error);
    }
}

// Initialize
document.addEventListener('DOMContentLoaded', () => {
    console.log('=== DOM Content Loaded ===');
    console.log('window.onDownloadProgress defined:', typeof window.onDownloadProgress);

    loadLanguage(); // Load language first
    checkServerStatus();
    loadStore();
    loadLibrary();

    // Setup search
    document.getElementById('searchInput').addEventListener('input', debounce(handleSearch, 300));

    // Check for updates periodically
    setInterval(checkForUpdates, 300000); // Every 5 minutes

    // Check server status periodically
    setInterval(checkServerStatus, 10000); // Every 10 seconds

    // Poll for download progress every 5 seconds (reduced from 1s to prevent memory issues)
    setInterval(pollDownloadProgress, 5000);

    // Setup context menu
    setupContextMenu();

    // Close context menu when clicking outside
    document.addEventListener('click', (e) => {
        const menu = document.getElementById('contextMenu');
        if (!menu.contains(e.target)) {
            hideContextMenu();
        }
    });

    console.log('=== Initialization complete ===');
});

// Check server status
async function checkServerStatus() {
    const statusDot = document.getElementById('statusDot');
    const statusText = document.getElementById('statusText');

    try {
        const result = await callBackend('getApps', { limit: 1 });
        serverOnline = true;
        statusDot.className = 'w-3 h-3 rounded-full bg-green-500';
        statusText.textContent = 'Server Online';
        statusText.className = 'text-sm font-medium text-green-400';
    } catch (error) {
        serverOnline = false;
        statusDot.className = 'w-3 h-3 rounded-full bg-red-500 animate-pulse';
        statusText.textContent = 'Server Offline';
        statusText.className = 'text-sm font-medium text-red-400';
    }
}

// Tab switching
function switchTab(tab) {
    currentTab = tab;

    // Update tab styles
    document.querySelectorAll('nav button').forEach(btn => {
        btn.classList.remove('tab-active');
    });
    document.getElementById('tab-' + tab).classList.add('tab-active');

    // Show/hide views
    document.getElementById('storeView').classList.add('hidden');
    document.getElementById('libraryView').classList.add('hidden');
    document.getElementById('downloadsView').classList.add('hidden');
    document.getElementById('appDetails').classList.remove('active');

    if (tab === 'store') {
        document.getElementById('storeView').classList.remove('hidden');
        loadStore();
    } else if (tab === 'library') {
        document.getElementById('libraryView').classList.remove('hidden');
        loadLibrary();
    } else if (tab === 'downloads') {
        document.getElementById('downloadsView').classList.remove('hidden');
        loadBandwidthLimit();
        updateDownloadsView();
    }
}

// Load store apps
async function loadStore() {
    try {
        const type = document.getElementById('typeFilter').value;
        const search = document.getElementById('searchInput').value;

        let params = { sort_by: 'updated_at', sort_order: 'desc' };
        if (type) params.type = type;
        if (search) params.search = search;
        if (currentFilter === 'featured') params.featured = true;

        console.log('Loading store with params:', params);
        const result = await callBackend('getApps', params);
        console.log('Store result:', result);
        console.log('Result type:', typeof result, 'Is array:', Array.isArray(result));

        storeApps = result || [];
        console.log('storeApps:', storeApps.length, 'apps');

        renderStore();
    } catch (error) {
        console.error('Failed to load store:', error);
    }
}

// Render store apps
function renderStore() {
    const grid = document.getElementById('storeGrid');
    const empty = document.getElementById('emptyStore');

    if (!grid) {
        console.error('storeGrid element not found');
        return;
    }

    if (storeApps.length === 0) {
        grid.classList.add('hidden');
        if (empty) empty.classList.remove('hidden');
        return;
    }

    grid.classList.remove('hidden');
    if (empty) empty.classList.add('hidden');

    grid.innerHTML = storeApps.map(app => `
        <div class="app-card bg-gray-800 rounded-lg overflow-hidden shadow-lg cursor-pointer" onclick="showDetails('${app.id}')">
            <img src="${getImageUrl(app.cover_image)}"
                 alt="${app.name}" class="w-full h-64 object-cover">
            <div class="p-4">
                <h3 class="text-xl font-bold mb-2">${app.name}</h3>
                <p class="text-sm text-gray-400 mb-2 line-clamp-2">${app.description || t('no_description')}</p>
                <div class="flex items-center justify-between">
                    <span class="px-2 py-1 bg-purple-600 rounded text-xs">${t(app.type)}</span>
                    <span class="text-xs text-gray-500">${formatBytes(app.size)}</span>
                </div>
            </div>
        </div>
    `).join('');
}

// Load library apps
async function loadLibrary() {
    try {
        const result = await callBackend('getLibrary', {});
        libraryApps = result || [];
        renderLibrary();
    } catch (error) {
        console.error('Failed to load library:', error);
    }
}

// Render library apps
function renderLibrary() {
    const grid = document.getElementById('libraryGrid');
    const empty = document.getElementById('emptyLibrary');

    if (!grid) {
        console.error('libraryGrid element not found');
        return;
    }

    if (libraryApps.length === 0) {
        grid.classList.add('hidden');
        if (empty) empty.classList.remove('hidden');
        return;
    }

    grid.classList.remove('hidden');
    if (empty) empty.classList.add('hidden');

    grid.innerHTML = libraryApps.map(app => `
        <div class="app-card bg-gray-800 rounded-lg overflow-hidden shadow-lg"
             oncontextmenu="showContextMenu(event, '${app.app_id}'); return false;">
            <img src="${getImageUrl(app.cached_metadata?.cover_image)}"
                 alt="${app.name}" class="w-full h-64 object-cover">
            <div class="p-4">
                <h3 class="text-xl font-bold mb-2">${app.name}</h3>
                <p class="text-sm text-gray-400 mb-3">${t('version')} ${app.version}</p>
                <button onclick="launchApp('${app.app_id}')"
                        class="w-full px-4 py-2 bg-gradient-to-r from-purple-600 to-blue-600 hover:from-purple-700 hover:to-blue-700 rounded-lg font-semibold transition">
                    <i class="fas fa-play mr-2"></i>${t('play')}
                </button>
            </div>
        </div>
    `).join('');
}

// Show app details
async function showDetails(appId) {
    try {
        const result = await callBackend('getAppDetails', { id: appId });
        const app = result;

        document.getElementById('detailCover').src = getImageUrl(app.cover_image);
        document.getElementById('detailName').textContent = app.name;
        document.getElementById('detailType').textContent = t(app.type);
        document.getElementById('detailVersion').textContent = 'v' + app.version;
        document.getElementById('detailDeveloper').textContent = app.developer || t('unknown');
        document.getElementById('detailPublisher').textContent = app.publisher || t('unknown');
        document.getElementById('detailReleaseDate').textContent = new Date(app.release_date).toLocaleDateString();
        document.getElementById('detailSize').textContent = formatBytes(app.size);
        document.getElementById('detailDescription').textContent = app.description || t('no_description');

        // Tags
        const tagsHtml = (app.tags || []).map(tag =>
            `<span class="px-3 py-1 bg-gray-700 rounded-lg text-sm">${tag}</span>`
        ).join('');
        document.getElementById('detailTags').innerHTML = tagsHtml;

        // Screenshots
        const screenshotsHtml = (app.screenshots || []).map(url =>
            `<img src="${getImageUrl(url)}" alt="Screenshot" class="w-full h-32 object-cover rounded">`
        ).join('');
        document.getElementById('detailScreenshots').innerHTML = screenshotsHtml;

        // Action button
        const installed = libraryApps.find(lib => lib.app_id === appId);
        let actionButton = '';
        if (installed) {
            actionButton = `
                <button onclick="launchApp('${appId}')" class="w-full px-6 py-3 bg-gradient-to-r from-purple-600 to-blue-600 hover:from-purple-700 hover:to-blue-700 rounded-lg font-bold text-lg transition">
                    <i class="fas fa-play mr-2"></i>${t('play')}
                </button>
                <button onclick="checkForUpdate('${appId}')" class="w-full px-6 py-3 bg-gray-700 hover:bg-gray-600 rounded-lg font-semibold transition mt-2">
                    <i class="fas fa-sync mr-2"></i>${t('check_updates')}
                </button>
            `;
        } else {
            actionButton = `
                <button onclick="installApp('${appId}')" class="w-full px-6 py-3 bg-gradient-to-r from-green-600 to-emerald-600 hover:from-green-700 hover:to-emerald-700 rounded-lg font-bold text-lg transition">
                    <i class="fas fa-download mr-2"></i>${t('install')}
                </button>
            `;
        }
        document.getElementById('detailActions').innerHTML = actionButton;

        // Hide all views
        document.getElementById('storeView').classList.add('hidden');
        document.getElementById('libraryView').classList.add('hidden');
        document.getElementById('downloadsView').classList.add('hidden');

        // Show details view
        document.getElementById('appDetails').classList.add('active');
    } catch (error) {
        showToast('Failed to load app details: ' + error.message, 'error');
    }
}

function closeDetails() {
    document.getElementById('appDetails').classList.remove('active');

    // Show the appropriate view based on current tab
    if (currentTab === 'store') {
        document.getElementById('storeView').classList.remove('hidden');
    } else if (currentTab === 'library') {
        document.getElementById('libraryView').classList.remove('hidden');
    } else if (currentTab === 'downloads') {
        document.getElementById('downloadsView').classList.remove('hidden');
    }
}

// Install app
async function installApp(appId) {
    if (!serverOnline) {
        showToast(t('server_offline_error'), 'error');
        return;
    }

    try {
        await callBackend('install', { id: appId });
        showToast(t('installation_started'), 'success');

        // Switch to downloads tab
        switchTab('downloads');
    } catch (error) {
        showToast(t('failed_install') + ': ' + error.message, 'error');
    }
}

// Launch app
async function launchApp(appId, params = '') {
    try {
        await callBackend('launchApp', { id: appId, params: params });
        showToast('Application launched', 'success');
    } catch (error) {
        showToast('Failed to launch: ' + error.message, 'error');
    }
}

// Check for update
async function checkForUpdate(appId) {
    try {
        const result = await callBackend('checkUpdate', { id: appId });
        // result is an UpdateInfo object or null if no update available
        if (result && result.latest_version) {
            const confirmed = await showConfirm(
                `Update available: v${result.latest_version}\nSize: ${formatBytes(result.update_size)}\n\nInstall now?`,
                'Update Available'
            );

            if (confirmed) {
                await callBackend('update', { id: appId });
                showToast('Update started! Check Downloads tab.', 'success');
                switchTab('downloads');
            }
        } else {
            showToast('You have the latest version', 'info');
        }
    } catch (error) {
        showToast('Failed to check for updates: ' + error.message, 'error');
    }
}

// Uninstall app
async function uninstallApp(appId) {
    const confirmed = await showConfirm(
        'Are you sure you want to uninstall this app? All local data will be removed.',
        'Confirm Uninstall'
    );

    if (confirmed) {
        try {
            await callBackend('uninstallApp', { id: appId });
            showToast('App uninstalled successfully', 'success');
            loadLibrary();
        } catch (error) {
            showToast('Failed to uninstall: ' + error.message, 'error');
        }
    }
}

// Verify app integrity
async function verifyApp(appId) {
    try {
        showToast('Verifying app files...', 'info');
        const result = await callBackend('verifyApp', { id: appId });

        if (result.valid) {
            showToast('All files are valid!', 'success');
        } else {
            const confirmed = await showConfirm(
                `Found ${result.invalid_files.length} corrupted files. Repair now?`,
                'Verification Failed'
            );

            if (confirmed) {
                await callBackend('repairApp', { id: appId });
                showToast('Repair started!', 'success');
            }
        }
    } catch (error) {
        showToast('Verification failed: ' + error.message, 'error');
    }
}

// Create desktop shortcut
async function createShortcut(appId) {
    try {
        await callBackend('createShortcut', { id: appId });
        showToast('Desktop shortcut created', 'success');
    } catch (error) {
        showToast('Failed to create shortcut: ' + error.message, 'error');
    }
}

// Check for updates for all apps
async function checkForUpdates() {
    try {
        const result = await callBackend('checkUpdates', {});
        // Result is an array of UpdateInfo, not an object with updates field
        if (result && Array.isArray(result) && result.length > 0) {
            showToast(`${result.length} update(s) available!`, 'info');
        }
    } catch (error) {
        console.error('Failed to check updates:', error);
    }
}

// Helper function to escape strings for use in HTML attributes
function escapeHtml(str) {
    if (typeof str !== 'string') str = String(str);
    return str.replace(/'/g, '&apos;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

// Update downloads view
function updateDownloadsView() {
    console.log('=== updateDownloadsView called ===');
    console.log('Active downloads count:', activeDownloads.size);
    console.log('Active downloads:', Array.from(activeDownloads.entries()));

    const list = document.getElementById('downloadsList');
    const empty = document.getElementById('emptyDownloads');

    console.log('downloadsList element:', list);
    console.log('emptyDownloads element:', empty);

    if (activeDownloads.size === 0) {
        console.log('No active downloads, showing empty message');
        if (list) list.classList.add('hidden');
        if (empty) empty.classList.remove('hidden');
        return;
    }

    console.log('Rendering', activeDownloads.size, 'downloads');
    if (list) list.classList.remove('hidden');
    if (empty) empty.classList.add('hidden');

    if (!list) {
        console.error('downloadsList element not found!');
        return;
    }

    console.log('Building HTML for downloads...');
    list.innerHTML = Array.from(activeDownloads.entries()).map(([appId, progress]) => {
        // Ensure appId is a simple string, not nested JSON
        let cleanAppId = appId;
        if (typeof appId === 'string' && appId.includes('{')) {
            console.warn('Detected potentially malformed appId:', appId);
            // Try to extract the real ID
            try {
                let parsed = JSON.parse(appId);
                while (typeof parsed === 'object' && parsed.id) {
                    parsed = parsed.id;
                }
                if (typeof parsed === 'string') {
                    cleanAppId = parsed;
                }
            } catch (e) {
                console.error('Failed to parse nested appId, using as-is');
            }
        }
        appId = cleanAppId;
        const percentage = progress.percentage || 0;
        const speed = progress.speed || 0;
        const downloadedBytes = progress.downloaded_bytes || 0;
        const totalBytes = progress.total_bytes || 0;
        const completedFiles = progress.completed_files || 0;
        const totalFiles = progress.total_files || 0;
        const isFailed = progress.status === 'failed';

        const speedFormatted = formatSpeed(speed);
        const eta = calculateETA(totalBytes - downloadedBytes, speed);
        const isUpdate = progress.is_update || false;
        const canCancel = progress.cancelable !== false;

        // Show error state for failed downloads
        if (isFailed) {
            return `
            <div class="bg-red-900 border-2 border-red-600 rounded-lg p-6 shadow-lg">
                <div class="flex justify-between items-start mb-4">
                    <div class="flex-1">
                        <div class="flex items-center space-x-2 mb-1">
                            <i class="fas fa-exclamation-triangle text-red-400"></i>
                            <h3 class="text-xl font-bold text-red-200">${progress.app_name || progress.app_id}</h3>
                            <span class="px-2 py-1 bg-red-700 rounded text-xs">${t('failed')}</span>
                        </div>
                        <p class="text-sm text-red-300">${progress.error || t('download_failed')}</p>
                    </div>
                </div>
                <button onclick="activeDownloads.delete('${appId}'); updateDownloadsView();"
                        class="w-full px-3 py-2 bg-red-700 hover:bg-red-800 rounded font-semibold transition">
                    <i class="fas fa-times mr-2"></i>${t('dismiss')}
                </button>
            </div>
            `;
        }

        return `
        <div class="bg-gray-800 rounded-lg p-6 shadow-lg">
            <div class="flex justify-between items-start mb-4">
                <div class="flex-1">
                    <div class="flex items-center space-x-2 mb-1">
                        <h3 class="text-xl font-bold">${progress.app_name || progress.app_id}</h3>
                        ${isUpdate ? `<span class="px-2 py-1 bg-blue-600 rounded text-xs">${t('update_badge')}</span>` : `<span class="px-2 py-1 bg-green-600 rounded text-xs">${t('new')}</span>`}
                    </div>
                    <p class="text-sm text-gray-400">${progress.current_file || t('preparing')}</p>
                </div>
                <div class="text-right">
                    <div class="text-2xl font-bold text-purple-400">${percentage.toFixed(1)}%</div>
                    <div class="text-sm text-green-400 font-semibold">${speedFormatted}</div>
                </div>
            </div>

            <!-- Progress Bar -->
            <div class="relative w-full bg-gray-700 rounded-full h-4 mb-3 overflow-hidden">
                <div class="progress-bar bg-gradient-to-r from-purple-600 to-blue-600 h-4 rounded-full transition-all duration-300"
                     style="width: ${percentage}%"></div>
                <div class="absolute inset-0 flex items-center justify-center text-xs font-bold text-white">
                    ${formatBytes(downloadedBytes)} / ${formatBytes(totalBytes)}
                </div>
            </div>

            <!-- Stats Grid -->
            <div class="grid grid-cols-3 gap-4 text-sm mb-3">
                <div class="text-center p-2 bg-gray-700 rounded">
                    <div class="text-gray-400">${t('files')}</div>
                    <div class="font-semibold">${completedFiles} / ${totalFiles}</div>
                </div>
                <div class="text-center p-2 bg-gray-700 rounded">
                    <div class="text-gray-400">${t('speed')}</div>
                    <div class="font-semibold text-green-400">${speedFormatted}</div>
                </div>
                <div class="text-center p-2 bg-gray-700 rounded">
                    <div class="text-gray-400">${t('remaining')}</div>
                    <div class="font-semibold">${eta}</div>
                </div>
            </div>

            <!-- Control Buttons -->
            <div class="flex space-x-2">
                ${!isUpdate ? `
                    <!-- For new installations: show pause and cancel buttons -->
                    ${progress.status === 'paused' ? `
                        <button onclick="resumeDownload('${appId}')" class="flex-1 px-3 py-2 bg-green-600 hover:bg-green-700 rounded font-semibold transition">
                            <i class="fas fa-play mr-2"></i>${t('resume')}
                        </button>
                        <button onclick="cancelDownload('${appId}')" class="flex-1 px-3 py-2 bg-red-600 hover:bg-red-700 rounded font-semibold transition">
                            <i class="fas fa-times mr-2"></i>${t('cancel')}
                        </button>
                    ` : `
                        <button onclick="pauseDownload('${appId}')" class="flex-1 px-3 py-2 bg-yellow-600 hover:bg-yellow-700 rounded font-semibold transition">
                            <i class="fas fa-pause mr-2"></i>${t('pause')}
                        </button>
                        <button onclick="cancelDownload('${appId}')" class="flex-1 px-3 py-2 bg-red-600 hover:bg-red-700 rounded font-semibold transition">
                            <i class="fas fa-times mr-2"></i>${t('cancel')}
                        </button>
                    `}
                ` : `
                    <!-- For updates: show pause/resume only (no cancel) -->
                    ${progress.status === 'paused' ? `
                        <button onclick="resumeDownload('${appId}')" class="w-full px-3 py-2 bg-green-600 hover:bg-green-700 rounded font-semibold transition">
                            <i class="fas fa-play mr-2"></i>${t('resume')}
                        </button>
                    ` : `
                        <button onclick="pauseDownload('${appId}')" class="w-full px-3 py-2 bg-yellow-600 hover:bg-yellow-700 rounded font-semibold transition">
                            <i class="fas fa-pause mr-2"></i>${t('pause')}
                        </button>
                    `}
                `}
            </div>
        </div>
    `;
    }).join('');

    console.log('HTML built, length:', list.innerHTML.length);
    console.log('First 200 chars:', list.innerHTML.substring(0, 200));

    // Update badge
    const badge = document.getElementById('downloadBadge');
    if (activeDownloads.size > 0) {
        if (badge) {
            badge.textContent = activeDownloads.size;
            badge.classList.remove('hidden');
            console.log('Badge updated to:', activeDownloads.size);
        }
    } else {
        if (badge) badge.classList.add('hidden');
    }

    console.log('=== updateDownloadsView complete ===');
}

// Format speed in appropriate unit
function formatSpeed(bytesPerSecond) {
    if (bytesPerSecond === 0) return '-- KB/s';

    const kbps = bytesPerSecond / 1024;
    if (kbps < 1024) {
        return `${kbps.toFixed(1)} KB/s`;
    }

    const mbps = kbps / 1024;
    if (mbps < 1024) {
        return `${mbps.toFixed(2)} MB/s`;
    }

    const gbps = mbps / 1024;
    return `${gbps.toFixed(2)} GB/s`;
}

// Calculate ETA
function calculateETA(remainingBytes, speed) {
    if (speed === 0) return '-- min';

    const seconds = remainingBytes / speed;
    if (seconds < 60) {
        return `${Math.ceil(seconds)} sec`;
    }

    const minutes = seconds / 60;
    if (minutes < 60) {
        return `${Math.ceil(minutes)} min`;
    }

    const hours = minutes / 60;
    return `${Math.floor(hours)}h ${Math.ceil(minutes % 60)}min`;
}

// NOTE: onDownloadProgress is now defined at the top of the file
// This comment is here to mark where the old definition was

// Pause download
async function pauseDownload(appId) {
    try {
        console.log('pauseDownload called with appId:', appId);
        console.log('appId type:', typeof appId);

        // Ensure appId is a string and not already JSON-encoded
        let cleanAppId = appId;
        if (typeof appId === 'object') {
            cleanAppId = appId.id || String(appId);
        } else if (typeof appId === 'string') {
            // If it looks like JSON, parse it to get the actual ID
            try {
                const parsed = JSON.parse(appId);
                if (parsed && parsed.id) {
                    cleanAppId = parsed.id;
                }
            } catch (e) {
                // Not JSON, use as-is
                cleanAppId = appId;
            }
        }

        console.log('Using cleaned appId:', cleanAppId);
        await callBackend('pauseDownload', { id: cleanAppId });
        // Update will come from polling
    } catch (error) {
        showToast(t('failed_pause') + ': ' + error.message, 'error');
    }
}

// Resume download
async function resumeDownload(appId) {
    try {
        console.log('resumeDownload called with appId:', appId);
        console.log('appId type:', typeof appId);

        // Ensure appId is a string and not already JSON-encoded
        let cleanAppId = appId;
        if (typeof appId === 'object') {
            cleanAppId = appId.id || String(appId);
        } else if (typeof appId === 'string') {
            // If it looks like JSON, parse it to get the actual ID
            try {
                const parsed = JSON.parse(appId);
                if (parsed && parsed.id) {
                    cleanAppId = parsed.id;
                }
            } catch (e) {
                // Not JSON, use as-is
                cleanAppId = appId;
            }
        }

        console.log('Using cleaned appId:', cleanAppId);
        await callBackend('resumeDownload', { id: cleanAppId });
        // Update will come from polling
    } catch (error) {
        showToast(t('failed_resume') + ': ' + error.message, 'error');
    }
}

// Cancel download
async function cancelDownload(appId) {
    console.log('Cancelling download:', appId);

    // IMMEDIATE UI update - don't wait for backend
    activeDownloads.delete(appId);
    requestAnimationFrame(() => updateDownloadsView());

    try {
        // Ensure appId is a string
        let cleanAppId = appId;
        if (typeof appId === 'object') {
            cleanAppId = appId.id || String(appId);
        } else if (typeof appId === 'string') {
            try {
                const parsed = JSON.parse(appId);
                if (parsed && parsed.id) {
                    cleanAppId = parsed.id;
                }
            } catch (e) {
                // Not JSON, use as-is
                cleanAppId = appId;
            }
        }

        // Non-blocking backend call
        await callBackend('cancelDownload', { id: cleanAppId });
        showToast(t('download_cancelled'), 'info');
    } catch (error) {
        console.error('Cancel failed:', error);
        showToast(t('failed_cancel') + ': ' + error.message, 'error');
    }
}

// Pause download
async function pauseDownload(appId) {
    console.log('Pausing download:', appId);

    try {
        // Update UI immediately
        if (activeDownloads.has(appId)) {
            const progress = activeDownloads.get(appId);
            progress.status = 'paused';
            requestAnimationFrame(() => updateDownloadsView());
        }

        // Backend call
        await callBackend('pauseDownload', { id: appId });
        showToast(t('download_paused'), 'info');
    } catch (error) {
        console.error('Pause failed:', error);
        showToast('Failed to pause: ' + error.message, 'error');
    }
}

// Resume download
async function resumeDownload(appId) {
    console.log('Resuming download:', appId);

    try {
        // Update UI immediately
        if (activeDownloads.has(appId)) {
            const progress = activeDownloads.get(appId);
            progress.status = 'downloading';
            requestAnimationFrame(() => updateDownloadsView());
        }

        // Backend call
        await callBackend('resumeDownload', { id: appId });
        showToast(t('download_resumed'), 'info');
    } catch (error) {
        console.error('Resume failed:', error);
        showToast('Failed to resume: ' + error.message, 'error');
    }
}

// Utility functions
function setFilter(filter) {
    currentFilter = currentFilter === filter ? null : filter;
    loadStore();
}

function handleSearch() {
    loadStore();
}

function debounce(func, wait) {
    let timeout;
    return function(...args) {
        clearTimeout(timeout);
        timeout = setTimeout(() => func.apply(this, args), wait);
    };
}

function formatBytes(bytes) {
    if (!bytes || bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i];
}

// Toast notification system
function showToast(message, type = 'info') {
    const toast = document.createElement('div');
    toast.className = `fixed bottom-4 right-4 px-6 py-3 rounded-lg shadow-lg z-50 animate-slide-in ${
        type === 'success' ? 'bg-green-600' :
        type === 'error' ? 'bg-red-600' :
        type === 'warning' ? 'bg-yellow-600' :
        'bg-blue-600'
    }`;

    const icon = type === 'success' ? 'check-circle' :
                 type === 'error' ? 'exclamation-circle' :
                 type === 'warning' ? 'exclamation-triangle' :
                 'info-circle';

    toast.innerHTML = `
        <div class="flex items-center space-x-2">
            <i class="fas fa-${icon}"></i>
            <span>${message}</span>
        </div>
    `;

    document.body.appendChild(toast);

    setTimeout(() => {
        toast.classList.add('animate-slide-out');
        setTimeout(() => toast.remove(), 300);
    }, 3000);
}

// Confirm dialog
function showConfirm(message, title = 'Confirm') {
    return new Promise((resolve) => {
        const dialog = document.getElementById('confirmDialog');
        document.getElementById('confirmTitle').textContent = title;
        document.getElementById('confirmMessage').textContent = message;

        const okButton = document.getElementById('confirmOk');
        const cancelButton = document.getElementById('confirmCancel');

        // Remove old listeners
        const newOkButton = okButton.cloneNode(true);
        const newCancelButton = cancelButton.cloneNode(true);
        okButton.parentNode.replaceChild(newOkButton, okButton);
        cancelButton.parentNode.replaceChild(newCancelButton, cancelButton);

        document.getElementById('confirmOk').onclick = () => {
            dialog.classList.add('hidden');
            resolve(true);
        };

        document.getElementById('confirmCancel').onclick = () => {
            dialog.classList.add('hidden');
            resolve(false);
        };

        dialog.classList.remove('hidden');
    });
}

// Call backend function
async function callBackend(method, params) {
    // Map JavaScript method names to Go function names
    const methodMap = {
        'getApps': 'getApps',
        'getAppDetails': 'getAppDetails',
        'getLibrary': 'getLibrary',
        'install': 'install',
        'installApp': 'install',
        'update': 'update',
        'updateApp': 'update',
        'verify': 'verify',
        'verifyApp': 'verify',
        'repairApp': 'verify',  // Same as verify
        'launch': 'launch',
        'launchApp': 'launch',
        'launchWithParams': 'launchWithParams',
        'uninstall': 'uninstall',
        'uninstallApp': 'uninstall',
        'createShortcut': 'createShortcut',
        'checkUpdate': 'checkUpdates',
        'checkUpdates': 'checkUpdates',
        'checkAllUpdates': 'checkUpdates',
        'getConfig': 'getConfig',
        'setBandwidthLimit': 'setBandwidthLimit',
        'setLanguage': 'setLanguage',
        'getDownloadProgress': 'getDownloadProgress',
        'cancelDownload': 'cancelDownload',
        'pauseDownload': 'pauseDownload',
        'resumeDownload': 'resumeDownload'
    };

    const goMethod = methodMap[method] || method;

    // Only log for specific methods to avoid memory issues with polling
    const debugMethods = ['cancelDownload', 'pauseDownload', 'resumeDownload'];
    const shouldDebug = debugMethods.includes(method);

    if (shouldDebug) {
        console.log(`!!! callBackend: method=${method}, goMethod=${goMethod}, params=`, params);
    }

    try {
        // Check if the function exists
        if (typeof window[goMethod] !== 'function') {
            console.error('!!! Go function not found:', goMethod);
            throw new Error(`Backend function not available: ${goMethod}`);
        }

        // Call the Go function directly (it returns a Promise)
        const paramsJSON = JSON.stringify(params);

        if (shouldDebug) {
            console.log(`!!! callBackend: calling window.${goMethod}(${paramsJSON})`);
            console.log(`!!! About to AWAIT the backend call...`);
        }

        const resultJSON = await window[goMethod](paramsJSON);

        if (shouldDebug) {
            console.log(`!!! callBackend: AWAIT COMPLETED!`);
            console.log(`!!! callBackend: received resultJSON (type=${typeof resultJSON}):`, resultJSON);
        }

        // Check if resultJSON is undefined or null
        if (resultJSON === undefined || resultJSON === null) {
            console.error(`!!! Backend function ${goMethod} returned ${resultJSON}`);
            throw new Error(`Backend function returned ${resultJSON}`);
        }

        // Parse the result
        const result = JSON.parse(resultJSON);

        if (shouldDebug) {
            console.log(`!!! callBackend: parsed result:`, result);
        }

        // Check for error
        if (result && result.error) {
            throw new Error(result.error);
        }

        // Return the data field if it exists, otherwise return the whole result
        const returnValue = result.data !== undefined ? result.data : result;

        if (shouldDebug) {
            console.log(`!!! callBackend: returning:`, returnValue);
        }

        return returnValue;
    } catch (error) {
        console.error('!!! Error calling backend:', error);
        throw error;
    }
}

// Bandwidth limit controls
async function loadBandwidthLimit() {
    if (bandwidthLimitLoaded) return;

    try {
        const result = await callBackend('getConfig', {});
        const select = document.getElementById('bandwidthLimit');
        const text = document.getElementById('bandwidthLimitText');

        if (select) {
            select.value = result.bandwidth_limit || 0;
            updateBandwidthLimitText();
            bandwidthLimitLoaded = true;
        }
    } catch (error) {
        console.error('Failed to load bandwidth limit:', error);
    }
}

async function setBandwidthLimit() {
    const select = document.getElementById('bandwidthLimit');
    const limit = parseInt(select.value);

    try {
        await callBackend('setBandwidthLimit', { limit: limit });
        showToast('Bandwidth limit updated', 'success');
        updateBandwidthLimitText();
    } catch (error) {
        showToast('Failed to set bandwidth limit: ' + error.message, 'error');
    }
}

function updateBandwidthLimitText() {
    const select = document.getElementById('bandwidthLimit');
    const text = document.getElementById('bandwidthLimitText');
    const limit = parseInt(select.value);

    if (limit === 0) {
        text.textContent = 'Keine Begrenzung';
    } else {
        text.textContent = formatBytes(limit) + '/s';
    }
}

// Context Menu
function setupContextMenu() {
    document.getElementById('ctxLaunch').addEventListener('click', () => {
        if (currentContextAppId) {
            launchApp(currentContextAppId);
        }
        hideContextMenu();
    });

    document.getElementById('ctxLaunchParams').addEventListener('click', () => {
        if (currentContextAppId) {
            showLaunchParamsDialog(currentContextAppId);
        }
        hideContextMenu();
    });

    document.getElementById('ctxShortcut').addEventListener('click', () => {
        if (currentContextAppId) {
            createShortcut(currentContextAppId);
        }
        hideContextMenu();
    });

    document.getElementById('ctxVerify').addEventListener('click', () => {
        if (currentContextAppId) {
            verifyApp(currentContextAppId);
        }
        hideContextMenu();
    });

    document.getElementById('ctxUninstall').addEventListener('click', () => {
        if (currentContextAppId) {
            uninstallApp(currentContextAppId);
        }
        hideContextMenu();
    });
}

function showContextMenu(event, appId) {
    event.preventDefault();
    currentContextAppId = appId;

    const menu = document.getElementById('contextMenu');
    menu.style.left = event.pageX + 'px';
    menu.style.top = event.pageY + 'px';
    menu.classList.remove('hidden');
}

function hideContextMenu() {
    document.getElementById('contextMenu').classList.add('hidden');
    currentContextAppId = null;
}

// Launch Parameters Dialog
function showLaunchParamsDialog(appId) {
    const dialog = document.getElementById('launchParamsDialog');
    dialog.classList.remove('hidden');

    document.getElementById('launchParamsConfirm').onclick = () => {
        const params = document.getElementById('launchParamsInput').value;
        launchApp(appId, params);
        hideLaunchParamsDialog();
    };

    document.getElementById('launchParamsCancel').onclick = hideLaunchParamsDialog;
}

function hideLaunchParamsDialog() {
    document.getElementById('launchParamsDialog').classList.add('hidden');
    document.getElementById('launchParamsInput').value = '';
}

// Settings Dialog
function showSettings() {
    const dialog = document.getElementById('settingsDialog');
    const languageSelect = document.getElementById('languageSelect');
    languageSelect.value = currentLanguage;
    dialog.classList.remove('hidden');
}

function closeSettings() {
    document.getElementById('settingsDialog').classList.add('hidden');
}

// Change language
async function changeLanguage(lang) {
    currentLanguage = lang;
    // Save to backend config instead of localStorage
    try {
        await callBackend('setLanguage', { language: lang });
    } catch (error) {
        console.error('Failed to save language:', error);
    }
    updateUILanguage();
}

// Update all UI text with translations
function updateUILanguage() {
    // Update all elements with data-i18n attribute
    document.querySelectorAll('[data-i18n]').forEach(el => {
        const key = el.getAttribute('data-i18n');
        if (el.tagName === 'INPUT' && el.type === 'text') {
            el.placeholder = t(key);
        } else {
            el.textContent = t(key);
        }
    });

    // Re-render dynamic content
    renderStore();
    renderLibrary();
    updateDownloadsView();
}

// Load saved language on startup
async function loadLanguage() {
    try {
        const config = await callBackend('getConfig', {});
        if (config.language && translations[config.language]) {
            currentLanguage = config.language;
        }
    } catch (error) {
        console.error('Failed to load language:', error);
    }
    updateUILanguage();
}
