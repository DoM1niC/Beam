const API_BASE = '/api';
let currentEditId = null;

// Load apps on page load
document.addEventListener('DOMContentLoaded', () => {
    loadApps();

    // Setup form submit
    document.getElementById('appForm').addEventListener('submit', handleSubmit);

    // Setup filters
    document.getElementById('searchInput').addEventListener('input', debounce(loadApps, 500));
});

// Debounce function
function debounce(func, wait) {
    let timeout;
    return function executedFunction(...args) {
        const later = () => {
            clearTimeout(timeout);
            func(...args);
        };
        clearTimeout(timeout);
        timeout = setTimeout(later, wait);
    };
}

// Format date to German format (DD.MM.YYYY)
function formatDateGerman(dateString) {
    if (!dateString) return '';
    const date = new Date(dateString);
    const day = String(date.getDate()).padStart(2, '0');
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const year = date.getFullYear();
    return `${day}.${month}.${year}`;
}

// Load apps from API
async function loadApps() {
    const search = document.getElementById('searchInput').value;
    const type = document.getElementById('typeFilter').value;
    const sortBy = document.getElementById('sortBy').value;

    let url = `${API_BASE}/apps?sort_by=${sortBy}&sort_order=desc`;
    if (search) url += `&search=${encodeURIComponent(search)}`;
    if (type) url += `&type=${type}`;

    try {
        const response = await fetch(url);
        const apps = await response.json();

        displayApps(apps);
    } catch (error) {
        console.error('Failed to load apps:', error);
        showError('Failed to load apps');
    }
}

// Display apps in grid
function displayApps(apps) {
    const grid = document.getElementById('appsGrid');
    const emptyState = document.getElementById('emptyState');

    if (!apps || apps.length === 0) {
        grid.innerHTML = '';
        emptyState.classList.remove('hidden');
        return;
    }

    emptyState.classList.add('hidden');

    grid.innerHTML = apps.map(app => `
        <div class="app-card bg-gray-800 rounded-lg shadow-lg overflow-hidden">
            <div class="relative h-48 bg-gray-700">
                ${app.cover_image ?
                    `<img src="${app.cover_image}" alt="${app.name}" class="w-full h-full object-cover">` :
                    `<div class="flex items-center justify-center h-full">
                        <i class="fas fa-${app.type === 'game' ? 'gamepad' : 'cube'} text-6xl text-gray-600"></i>
                    </div>`
                }
                ${app.featured ? '<span class="absolute top-2 right-2 bg-yellow-500 text-black px-3 py-1 rounded-full text-xs font-bold">Featured</span>' : ''}
            </div>

            <div class="p-4">
                <div class="flex items-start justify-between mb-2">
                    <h3 class="text-xl font-bold truncate flex-1">${app.name}</h3>
                    <span class="ml-2 px-2 py-1 bg-purple-600 rounded text-xs">${app.type}</span>
                </div>

                <p class="text-gray-400 text-sm mb-3 line-clamp-2">${app.description || 'No description'}</p>

                <div class="flex items-center justify-between text-sm text-gray-400 mb-4">
                    <span><i class="fas fa-code-branch mr-1"></i>v${app.version}</span>
                    <span><i class="fas fa-hdd mr-1"></i>${formatBytes(app.size)}</span>
                </div>

                ${app.tags && app.tags.length > 0 ? `
                    <div class="flex flex-wrap gap-1 mb-4">
                        ${app.tags.slice(0, 3).map(tag => `
                            <span class="px-2 py-1 bg-gray-700 rounded text-xs">${tag}</span>
                        `).join('')}
                    </div>
                ` : ''}

                <div class="grid grid-cols-2 gap-2">
                    <button onclick="editApp('${app.id}')" class="px-3 py-2 bg-blue-600 hover:bg-blue-700 rounded font-semibold text-sm transition">
                        <i class="fas fa-edit mr-1"></i>Edit
                    </button>
                    <button onclick="showUploadModal('${app.id}')" class="px-3 py-2 bg-green-600 hover:bg-green-700 rounded font-semibold text-sm transition">
                        <i class="fas fa-upload mr-1"></i>Files
                    </button>
                    <button onclick="regenerateManifest('${app.id}')" class="px-3 py-2 bg-purple-600 hover:bg-purple-700 rounded font-semibold text-sm transition">
                        <i class="fas fa-sync mr-1"></i>Manifest
                    </button>
                    <button onclick="deleteApp('${app.id}', '${app.name}')" class="px-3 py-2 bg-red-600 hover:bg-red-700 rounded font-semibold text-sm transition">
                        <i class="fas fa-trash mr-1"></i>Delete
                    </button>
                </div>
            </div>
        </div>
    `).join('');
}

// Format bytes to human readable
function formatBytes(bytes) {
    if (!bytes || bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i];
}

// Show add app modal
function showAddAppModal() {
    currentEditId = null;
    document.getElementById('modalTitle').textContent = 'Add New App';
    document.getElementById('appForm').reset();
    document.getElementById('appId').value = '';
    document.getElementById('appModal').classList.add('active');
}

// Edit app
async function editApp(id) {
    try {
        const response = await fetch(`${API_BASE}/apps/${id}`);
        const app = await response.json();

        currentEditId = id;
        document.getElementById('modalTitle').textContent = 'Edit App';
        document.getElementById('appId').value = app.id;
        document.getElementById('appName').value = app.name;
        document.getElementById('appVersion').value = app.version;
        document.getElementById('appType').value = app.type;
        document.getElementById('appExecutable').value = app.executable;
        document.getElementById('appDeveloper').value = app.developer || '';
        document.getElementById('appPublisher').value = app.publisher || '';
        document.getElementById('appDescription').value = app.description || '';
        document.getElementById('appTags').value = app.tags ? app.tags.join(', ') : '';
        document.getElementById('appFeatured').checked = app.featured;

        if (app.release_date) {
            const date = new Date(app.release_date);
            document.getElementById('appReleaseDate').value = date.toISOString().split('T')[0];
        }

        document.getElementById('appModal').classList.add('active');
    } catch (error) {
        console.error('Failed to load app:', error);
        showError('Failed to load app details');
    }
}

// Handle form submit
async function handleSubmit(e) {
    e.preventDefault();

    const appId = document.getElementById('appId').value;
    const tags = document.getElementById('appTags').value
        .split(',')
        .map(t => t.trim())
        .filter(t => t);

    // Handle release date - convert to ISO format
    let releaseDate = document.getElementById('appReleaseDate').value;
    if (releaseDate) {
        // Input type=date returns YYYY-MM-DD, convert to ISO
        releaseDate = new Date(releaseDate).toISOString();
    } else {
        releaseDate = new Date().toISOString();
    }

    const app = {
        name: document.getElementById('appName').value,
        version: document.getElementById('appVersion').value,
        type: document.getElementById('appType').value,
        executable: document.getElementById('appExecutable').value,
        developer: document.getElementById('appDeveloper').value,
        publisher: document.getElementById('appPublisher').value,
        description: document.getElementById('appDescription').value,
        tags: tags,
        featured: document.getElementById('appFeatured').checked,
        release_date: releaseDate,
    };

    try {
        const url = appId ? `${API_BASE}/apps/${appId}` : `${API_BASE}/apps`;
        const method = appId ? 'PUT' : 'POST';

        const response = await fetch(url, {
            method: method,
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(app)
        });

        if (!response.ok) {
            const errorData = await response.json();
            throw new Error(errorData.error || 'Server returned error: ' + response.status);
        }

        const savedApp = await response.json();
        console.log('App saved:', savedApp);

        // Upload cover image if selected
        const coverImage = document.getElementById('coverImage').files[0];
        if (coverImage && savedApp.id) {
            await uploadImage(savedApp.id, coverImage, 'cover');
        }

        // Upload screenshots if selected
        const screenshots = document.getElementById('screenshots').files;
        if (savedApp.id) {
            for (let i = 0; i < screenshots.length; i++) {
                await uploadImage(savedApp.id, screenshots[i], 'screenshot');
            }
        }

        closeModal();
        loadApps();
        showSuccess(appId ? 'App updated successfully' : 'App created successfully');
    } catch (error) {
        console.error('Failed to save app:', error);
        showError('Failed to save app: ' + error.message);
    }
}

// Upload image
async function uploadImage(appId, file, type) {
    const formData = new FormData();
    formData.append('image', file);
    formData.append('type', type);

    await fetch(`${API_BASE}/apps/${appId}/upload-image`, {
        method: 'POST',
        body: formData
    });
}

// Delete app
async function deleteApp(id, name) {
    if (!confirm(`Are you sure you want to delete "${name}"? This action cannot be undone.`)) {
        return;
    }

    try {
        await fetch(`${API_BASE}/apps/${id}`, { method: 'DELETE' });
        loadApps();
        showSuccess('App deleted successfully');
    } catch (error) {
        console.error('Failed to delete app:', error);
        showError('Failed to delete app');
    }
}

// Regenerate manifest
async function regenerateManifest(id) {
    try {
        await fetch(`${API_BASE}/apps/${id}/manifest/regenerate`, { method: 'POST' });
        showSuccess('Manifest regenerated successfully');
        loadApps();
    } catch (error) {
        console.error('Failed to regenerate manifest:', error);
        showError('Failed to regenerate manifest');
    }
}

// Show upload modal
function showUploadModal(appId) {
    document.getElementById('uploadAppId').value = appId;
    document.getElementById('uploadModal').classList.add('active');
}

// Import files from path
async function importFiles() {
    const appId = document.getElementById('uploadAppId').value;
    const folderPath = document.getElementById('folderPath').value.trim();

    if (!folderPath) {
        showError('Bitte geben Sie einen Ordner-Pfad an');
        return;
    }

    const progress = document.getElementById('uploadProgress');
    const status = document.getElementById('uploadStatus');
    const percent = document.getElementById('uploadPercent');

    progress.classList.remove('hidden');
    status.textContent = 'Importiere Dateien...';

    try {
        const response = await fetch(`${API_BASE}/apps/${appId}/import-path`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ path: folderPath })
        });

        if (!response.ok) {
            const errorData = await response.json();
            throw new Error(errorData.error || 'Import fehlgeschlagen');
        }

        const result = await response.json();
        status.textContent = `Import erfolgreich! ${result.total_files} Dateien importiert.`;
        percent.textContent = `${formatBytes(result.total_size)}`;

        setTimeout(() => {
            closeUploadModal();
            loadApps();
            showSuccess(`${result.total_files} Dateien erfolgreich importiert`);
        }, 2000);
    } catch (error) {
        console.error('Failed to import files:', error);
        showError('Import fehlgeschlagen: ' + error.message);
        progress.classList.add('hidden');
    }
}

// Close modals
function closeModal() {
    document.getElementById('appModal').classList.remove('active');
}

function closeUploadModal() {
    document.getElementById('uploadModal').classList.remove('active');
    document.getElementById('uploadProgress').classList.add('hidden');
    document.getElementById('uploadBar').style.width = '0%';
}

// Show notifications
function showSuccess(message) {
    // Simple alert for now - can be replaced with toast notifications
    alert(message);
}

function showError(message) {
    alert('Error: ' + message);
}
