(function () {
  'use strict';

  const FILE_STATUS = {
    NONE: 0,
    PDF: 1,
    AUDIO: 2,
    IMAGE: 3,
    VIDEO: 4,
    TEXT: 5,
    DOWNLOAD: 6,
  };

  const state = {
    baseUrl: '',
    spaceId: '',
    userName: '',
    isHost: false,
    maxUploadMB: 300,

    socket: null,
    reconnectAttempts: 0,
    reconnectTimer: null,
    spaceClosed: false,

    currentFileStatus: FILE_STATUS.NONE,
    currentFileVersion: 0,
    currentFileName: '',
    currentFileExt: '',
    currentFileSize: 0,
    currentFileSha256: '',

    // PDF state
    pdfDoc: null,
    pdfLoadedVersion: -1,
    pdfPage: 1,
    hostPdfPage: 1,
    pdfZoom: 1,
    pdfRendering: false,
    pdfPendingPage: null,
    pdfRenderTask: null,

    // Image state
    imgZoom: 1,

    // Media state
    activeMediaEl: null,
    hostMediaTime: 0,
    hostMediaPaused: true,
    lastMediaSyncSentAt: 0,

    // Text state
    sharedTextTitle: '',
    sharedTextContent: '',
    textFontSize: 1.0,

    // Guest sync
    followHost: true,

    // Chat state
    chatOpen: false,
    unreadCount: 0,
    floatingCaptions: true,
    seenChatIds: new Set(),

    // Upload XHR
    activeUploadXHR: null,
    selectedFile: null,

    toastTimer: null,
    copyResetTimer: null,
  };

  const dom = {};

  function qs(id) {
    return document.getElementById(id);
  }

  function initDom() {
    const body = document.body;
    state.baseUrl = (body.dataset.baseUrl || window.location.origin).replace(/\/+$/, '');
    state.spaceId = body.dataset.spaceId || '';
    state.userName = body.dataset.userName || '';
    state.isHost = body.dataset.isHost === 'true';
    state.maxUploadMB = parseInt(body.dataset.maxUploadMb || '300', 10) || 300;

    try {
      const savedFloat = localStorage.getItem('cciicc-floating-captions');
      if (savedFloat === 'false') state.floatingCaptions = false;
    } catch (_) {}

    dom.livePill = qs('live-status-pill');
    dom.onlineCount = qs('online-count');
    dom.onlineStatusText = qs('online-status-text');
    dom.copyLinkLabel = qs('copy-link-label');

    dom.emptyState = qs('empty-state');
    dom.pdfViewer = qs('pdf-viewer');
    dom.pdfCanvas = qs('pdf-render');
    dom.pdfScrollWrap = qs('pdf-scroll-wrap');
    dom.imageViewer = qs('media-image-viewer');
    dom.sharedImage = qs('shared-image');
    dom.avViewer = qs('media-av-viewer');
    dom.avCard = qs('av-card');
    dom.sharedVideo = qs('shared-video');
    dom.sharedAudio = qs('shared-audio');
    dom.audioVisual = qs('audio-visual');
    dom.audioFileName = qs('audio-file-name');
    dom.autoplayOverlay = qs('autoplay-unlock-overlay');
    dom.autoplayUnlockBtn = qs('autoplay-unlock-btn');
    dom.textViewer = qs('text-viewer');
    dom.sharedTextTitle = qs('shared-text-title');
    dom.sharedTextBody = qs('shared-text-body');
    dom.downloadViewer = qs('download-viewer');
    dom.downloadFileExt = qs('download-file-ext');
    dom.downloadFileName = qs('download-file-name');
    dom.downloadFileSize = qs('download-file-size');
    dom.downloadFileHashWrap = qs('download-file-hash-wrap');
    dom.downloadFileHash = qs('download-file-hash');
    dom.downloadFileLink = qs('download-file-link');

    dom.pdfControls = qs('pdf-controls');
    dom.prevPageBtn = qs('prev-page');
    dom.nextPageBtn = qs('next-page');
    dom.pageNum = qs('page-num');
    dom.pdfZoomOut = qs('pdf-zoom-out');
    dom.pdfZoomReset = qs('pdf-zoom-reset');
    dom.pdfZoomIn = qs('pdf-zoom-in');

    dom.imageControls = qs('image-controls');
    dom.imgZoomOut = qs('img-zoom-out');
    dom.imgZoomReset = qs('img-zoom-reset');
    dom.imgZoomIn = qs('img-zoom-in');

    dom.mediaControls = qs('media-controls');
    dom.playPauseBtn = qs('play-pause-btn');
    dom.progressBar = qs('progress-bar');
    dom.timeDisplay = qs('time-display');
    dom.muteBtn = qs('mute-btn');
    dom.volumeBar = qs('volume-bar');

    dom.textControls = qs('text-controls');
    dom.textSizeDown = qs('text-size-down');
    dom.textSizeUp = qs('text-size-up');

    dom.downloadControls = qs('download-controls');
    dom.downloadBarName = qs('download-bar-name');
    dom.downloadBarLink = qs('download-bar-link');

    dom.guestSyncBar = qs('guest-sync-bar');
    dom.syncToggleBtn = qs('sync-toggle-btn');
    dom.syncJumpBtn = qs('sync-jump-btn');

    dom.chatToggleBtn = qs('chat-toggle-btn');
    dom.chatCloseBtn = qs('chat-close-btn');
    dom.chatUnreadBadge = qs('chat-unread-badge');
    dom.chatList = qs('chat-list');
    dom.chatEmpty = qs('chat-empty');
    dom.floatingToggleBtn = qs('floating-toggle-btn');
    dom.commentForm = qs('comment_form');
    dom.commentInput = qs('comment');
    dom.commentSubmitBtn = qs('comment-submit-btn');

    dom.qrDialog = qs('qr-dialog');
    dom.shareDialog = qs('share-dialog');
    dom.exportDialog = qs('export-dialog');
    dom.closeSpaceDialog = qs('close-space-dialog');
    dom.spaceClosedDialog = qs('space-closed-dialog');
    dom.spaceClosedReason = qs('space-closed-reason');

    dom.fileInput = qs('fileInput');
    dom.fileDropzone = qs('file-dropzone');
    dom.selectedFileInfo = qs('selected-file-info');
    dom.selectedFileName = qs('selected-file-name');
    dom.selectedFileSize = qs('selected-file-size');
    dom.uploadProgressWrap = qs('upload-progress-wrap');
    dom.uploadProgressBar = qs('upload-progress-bar');
    dom.uploadProgressLabel = qs('upload-progress-label');
    dom.uploadProgressPct = qs('upload-progress-pct');
    dom.uploadButton = qs('uploadButton');
    dom.uploadCancelBtn = qs('upload-cancel-btn');
    dom.globalDropOverlay = qs('global-drop-overlay');

    dom.textShareForm = qs('text-share-form');
    dom.textTitleInput = qs('textTitleInput');
    dom.textContentInput = qs('textContentInput');
    dom.textShareButton = qs('textShareButton');

    dom.floatingChatLayer = qs('floating-chat-layer');
    dom.floatingEmojiLayer = qs('floating-emoji-layer');
    dom.toast = qs('toast');
  }

  // =========================================
  // Dialog Light-Dismiss Fallback (Safari)
  // =========================================
  function setupDialogFallbacks() {
    if (!('closedBy' in HTMLDialogElement.prototype)) {
      const outside = (e, dialog) => {
        const r = dialog.getBoundingClientRect();
        return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
      };
      document.querySelectorAll('dialog[closedby="any"]').forEach((dialog) => {
        let pressedOutside = false;
        dialog.addEventListener('pointerdown', (e) => {
          pressedOutside = outside(e, dialog);
        });
        dialog.addEventListener('pointerup', (e) => {
          if (pressedOutside && outside(e, dialog)) {
            dialog.close();
          }
        });
      });
    }

    document.querySelectorAll('dialog').forEach((dialog) => {
      dialog.addEventListener('close', () => {
        if (dialog === dom.closeSpaceDialog && dialog.returnValue === 'confirm') {
          closeSpaceRequest();
        }
        dialog.returnValue = '';
      });
    });
  }

  // =========================================
  // Helpers: Toast, Clipboard, Time, Bytes
  // =========================================
  function showToast(message) {
    if (!dom.toast) return;
    dom.toast.textContent = message;
    dom.toast.classList.add('is-visible');
    clearTimeout(state.toastTimer);
    state.toastTimer = setTimeout(() => {
      dom.toast.classList.remove('is-visible');
    }, 2400);
  }

  async function copyText(text, successMsg) {
    try {
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(text);
      } else {
        const ta = document.createElement('textarea');
        ta.value = text;
        ta.style.position = 'fixed';
        ta.style.opacity = '0';
        document.body.appendChild(ta);
        ta.select();
        document.execCommand('copy');
        ta.remove();
      }
      showToast(successMsg || '클립보드에 복사되었습니다');
      return true;
    } catch (err) {
      console.error('Clipboard error:', err);
      showToast('클립보드 복사에 실패했습니다');
      return false;
    }
  }

  function formatBytes(bytes) {
    if (!Number.isFinite(bytes) || bytes <= 0) return '0 B';
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
  }

  function formatTime(sec) {
    if (!Number.isFinite(sec) || sec < 0) return '0:00';
    const total = Math.floor(sec);
    const hrs = Math.floor(total / 3600);
    const mins = Math.floor((total % 3600) / 60);
    const secs = total % 60;
    const ss = secs < 10 ? '0' + secs : String(secs);
    if (hrs > 0) {
      const mm = mins < 10 ? '0' + mins : String(mins);
      return `${hrs}:${mm}:${ss}`;
    }
    return `${mins}:${ss}`;
  }

  function formatChatTimestamp(raw) {
    if (!raw) return '';
    // Convert RFC3339 UTC timestamp to user's browser local time (e.g. KST)
    if (raw.includes('T') || raw.endsWith('Z')) {
      const d = new Date(raw);
      if (!Number.isNaN(d.getTime())) {
        return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hour12: false });
      }
    }
    return raw;
  }

  // =========================================
  // WebSocket Connection & Auto-Reconnect
  // =========================================
  function setConnectionStatus(status, count) {
    if (!dom.livePill) return;
    dom.livePill.dataset.status = status;
    if (status === 'online') {
      const n = typeof count === 'number' && count > 0 ? count : parseInt(dom.onlineCount?.textContent || '1', 10) || 1;
      dom.onlineStatusText.textContent = '';
      const prefix = document.createElement('span');
      prefix.className = 'live-pill__prefix';
      prefix.textContent = '참여 ';
      dom.onlineStatusText.appendChild(prefix);
      const span = document.createElement('span');
      span.id = 'online-count';
      span.textContent = String(n);
      dom.onlineCount = span;
      dom.onlineStatusText.appendChild(span);
      dom.onlineStatusText.appendChild(document.createTextNode('명'));
    } else if (status === 'reconnecting') {
      dom.onlineStatusText.textContent = '재연결 중';
    } else {
      dom.onlineStatusText.textContent = '종료됨';
    }
  }

  function connectWebSocket() {
    if (state.spaceClosed) return;
    if (state.socket && (state.socket.readyState === WebSocket.OPEN || state.socket.readyState === WebSocket.CONNECTING)) {
      return;
    }

    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${proto}//${window.location.host}/ws`;
    const socket = new WebSocket(wsUrl);
    state.socket = socket;

    socket.onopen = () => {
      const wasReconnect = state.reconnectAttempts > 0;
      state.reconnectAttempts = 0;
      setConnectionStatus('online');
      if (wasReconnect) {
        showToast('실시간 연결이 복구되었습니다');
      }
    };

    socket.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        handleWsMessage(data);
      } catch (err) {
        console.error('WS JSON parse error:', err);
      }
    };

    socket.onclose = () => {
      if (state.spaceClosed) {
        setConnectionStatus('offline');
        return;
      }
      setConnectionStatus('reconnecting');
      const delay = Math.min(1000 * Math.pow(2, state.reconnectAttempts), 15000);
      state.reconnectAttempts++;
      clearTimeout(state.reconnectTimer);
      state.reconnectTimer = setTimeout(connectWebSocket, delay);
    };

    socket.onerror = () => {};
  }

  function handleWsMessage(data) {
    if (!data) return;
    const type = data.Sp_ws_type;

    if (type === 'init' || (!type && data.Sp_id)) {
      if (typeof data.OnlineCount === 'number') {
        setConnectionStatus('online', data.OnlineCount);
      }
      hydrateChatHistory(data.Sp_chats || []);
      applySpaceContentState(data);
      return;
    }

    switch (type) {
      case 'presence':
        if (typeof data.OnlineCount === 'number') {
          setConnectionStatus('online', data.OnlineCount);
        }
        break;

      case 'file_new': {
        const status = data.Sp_file_status || data.Sp_file_type || FILE_STATUS.NONE;
        const version = data.Sp_file_version || Date.now();
        const fileName = data.Sp_file_name || '';
        const fileExt = data.Sp_file_ext || '';
        const fileSize = data.Sp_file_size || 0;
        const fileSha256 = data.Sp_file_sha256 || '';
        const page = data.Sp_file_context && data.Sp_file_context > 0 ? data.Sp_file_context : 1;
        state.hostPdfPage = page;
        state.hostMediaTime = 0;
        state.hostMediaPaused = true;
        loadContentByStatus(status, {
          version,
          fileName,
          fileExt,
          fileSize,
          fileSha256,
          page,
          mediaTime: 0,
          mediaPaused: true,
        });
        if (!state.isHost) {
          showToast('호스트가 새 자료를 공유했습니다');
        }
        break;
      }

      case 'file_context': {
        const targetPage = parseInt(data.Sp_file_context, 10);
        if (!Number.isFinite(targetPage) || targetPage < 1) return;
        state.hostPdfPage = targetPage;

        if (state.currentFileStatus !== FILE_STATUS.PDF) {
          loadPDF(state.currentFileVersion || Date.now(), targetPage);
          return;
        }

        if (state.isHost) {
          if (state.pdfPage !== targetPage && state.pdfDoc) {
            state.pdfPage = targetPage;
            renderPdfPage(targetPage);
          }
          return;
        }

        if (state.followHost) {
          state.pdfPage = targetPage;
          if (state.pdfDoc) {
            renderPdfPage(targetPage);
          } else {
            loadPDF(state.currentFileVersion || Date.now(), targetPage);
          }
          updateGuestSyncUI();
        } else {
          updateGuestSyncUI();
        }
        break;
      }

      case 'text_update': {
        state.currentFileVersion = data.Sp_file_version || Date.now();
        renderSharedText(data.Sp_text_title || '', data.Sp_text_content || '');
        if (!state.isHost) {
          showToast('호스트가 텍스트 공지를 업데이트했습니다');
        }
        break;
      }

      case 'media_sync': {
        const t = typeof data.CurrentTime === 'number' ? data.CurrentTime : 0;
        const paused = Boolean(data.IsPaused);
        state.hostMediaTime = t;
        state.hostMediaPaused = paused;
        if (!state.isHost && state.followHost) {
          applyMediaSyncToGuest(t, paused);
        } else if (!state.isHost) {
          updateGuestSyncUI();
        }
        break;
      }

      case 'chat': {
        appendChatItem(
          {
            Sp_c_id: data.Sp_c_id,
            Sp_c_guestname: data.Sp_c_guestname,
            Sp_c_content: data.Sp_c_content,
            Sp_c_is_host: Boolean(data.Sp_c_is_host),
            Sp_c_timestamp: data.Sp_c_timestamp || '',
          },
          true
        );
        break;
      }

      case 'emoji': {
        if (data.Emoji) {
          spawnFloatingEmoji(data.Emoji);
        }
        break;
      }

      case 'space_closed': {
        state.spaceClosed = true;
        setConnectionStatus('offline');
        stopActiveMedia();
        if (dom.spaceClosedReason && data.Reason) {
          dom.spaceClosedReason.textContent = data.Reason;
        }
        if (dom.spaceClosedDialog && !dom.spaceClosedDialog.open) {
          dom.spaceClosedDialog.showModal();
        }
        break;
      }
    }
  }

  function applySpaceContentState(data) {
    const status = data.Sp_file_status || FILE_STATUS.NONE;
    const version = data.Sp_file_version || Date.now();
    const page = data.Sp_file_context && data.Sp_file_context > 0 ? data.Sp_file_context : 1;
    state.hostPdfPage = page;
    state.hostMediaTime = typeof data.Sp_media_time === 'number' ? data.Sp_media_time : 0;
    state.hostMediaPaused = data.Sp_media_paused !== undefined ? Boolean(data.Sp_media_paused) : true;

    if (status === FILE_STATUS.TEXT) {
      state.currentFileVersion = version;
      renderSharedText(data.Sp_text_title || '', data.Sp_text_content || '');
      return;
    }

    loadContentByStatus(status, {
      version,
      fileName: data.Sp_file_name || '',
      fileExt: data.Sp_file_ext || '',
      fileSize: data.Sp_file_size || 0,
      fileSha256: data.Sp_file_sha256 || '',
      page,
      mediaTime: state.hostMediaTime,
      mediaPaused: state.hostMediaPaused,
    });
  }

  // =========================================
  // Viewer Switching & Cleanup
  // =========================================
  function stopActiveMedia() {
    [dom.sharedVideo, dom.sharedAudio].forEach((el) => {
      if (!el) return;
      try {
        el.pause();
        el.removeAttribute('src');
        el.load();
      } catch (_) {}
      el.hidden = true;
    });
    if (dom.autoplayOverlay) dom.autoplayOverlay.hidden = true;
    state.activeMediaEl = null;
  }

  function hideAllViewers() {
    dom.emptyState.hidden = true;
    dom.pdfViewer.hidden = true;
    dom.imageViewer.hidden = true;
    dom.avViewer.hidden = true;
    dom.textViewer.hidden = true;
    if (dom.downloadViewer) dom.downloadViewer.hidden = true;

    dom.pdfControls.hidden = true;
    dom.imageControls.hidden = true;
    dom.mediaControls.hidden = true;
    dom.textControls.hidden = true;
    if (dom.downloadControls) dom.downloadControls.hidden = true;
    if (dom.guestSyncBar) dom.guestSyncBar.hidden = true;
  }

  function loadContentByStatus(status, opts) {
    const { version, fileName, fileExt, fileSize, fileSha256, page, mediaTime, mediaPaused } = opts;

    if (status === FILE_STATUS.NONE) {
      stopActiveMedia();
      hideAllViewers();
      state.currentFileStatus = FILE_STATUS.NONE;
      dom.emptyState.hidden = false;
      return;
    }

    if (status === FILE_STATUS.PDF) {
      stopActiveMedia();
      state.currentFileStatus = FILE_STATUS.PDF;
      state.currentFileVersion = version;
      state.currentFileName = fileName || 'document.pdf';
      state.pdfPage = page || 1;
      loadPDF(version, state.pdfPage);
      return;
    }

    if (status === FILE_STATUS.IMAGE) {
      stopActiveMedia();
      hideAllViewers();
      state.currentFileStatus = FILE_STATUS.IMAGE;
      state.currentFileVersion = version;
      state.currentFileName = fileName || 'image';
      state.imgZoom = 1;
      dom.sharedImage.style.transform = 'scale(1)';
      dom.sharedImage.src = `/space/file?v=${encodeURIComponent(version)}`;
      dom.sharedImage.alt = fileName ? `공유된 이미지: ${fileName}` : '호스트가 공유한 이미지';
      dom.imageViewer.hidden = false;
      dom.imageControls.hidden = false;
      updateImageZoomLabel();
      return;
    }

    if (status === FILE_STATUS.AUDIO || status === FILE_STATUS.VIDEO) {
      loadAudioVideo(status, version, fileName, mediaTime, mediaPaused);
      return;
    }

    if (status === FILE_STATUS.DOWNLOAD) {
      renderDownloadCard(version, fileName, fileExt, fileSize, fileSha256);
    }
  }

  function renderDownloadCard(version, fileName, fileExt, fileSize, fileSha256) {
    stopActiveMedia();
    hideAllViewers();

    state.currentFileStatus = FILE_STATUS.DOWNLOAD;
    state.currentFileVersion = version;
    state.currentFileName = fileName || 'shared-file';
    state.currentFileExt = fileExt || '';
    state.currentFileSize = fileSize || 0;
    state.currentFileSha256 = fileSha256 || '';

    const extLabel = fileExt ? `FILE · ${fileExt.toUpperCase()}` : 'FILE';
    if (dom.downloadFileExt) dom.downloadFileExt.textContent = extLabel;
    if (dom.downloadFileName) dom.downloadFileName.textContent = state.currentFileName;
    if (dom.downloadFileSize) dom.downloadFileSize.textContent = formatBytes(state.currentFileSize);

    if (dom.downloadFileHashWrap && dom.downloadFileHash) {
      if (state.currentFileSha256) {
        dom.downloadFileHash.textContent = state.currentFileSha256.slice(0, 12);
        dom.downloadFileHashWrap.hidden = false;
      } else {
        dom.downloadFileHashWrap.hidden = true;
      }
    }

    const dlUrl = `/space/file?v=${encodeURIComponent(version)}&download=1`;
    if (dom.downloadFileLink) dom.downloadFileLink.href = dlUrl;
    if (dom.downloadBarLink) dom.downloadBarLink.href = dlUrl;
    if (dom.downloadBarName) {
      dom.downloadBarName.textContent = `${state.currentFileName} (${formatBytes(state.currentFileSize)})`;
    }

    if (dom.downloadViewer) dom.downloadViewer.hidden = false;
    if (dom.downloadControls) dom.downloadControls.hidden = false;
  }

  // =========================================
  // PDF Viewer (No Redundant Re-downloads)
  // =========================================
  function loadPDF(version, targetPage) {
    hideAllViewers();
    dom.pdfViewer.hidden = false;
    dom.pdfControls.hidden = false;
    if (!state.isHost && dom.guestSyncBar) {
      dom.guestSyncBar.hidden = false;
    }

    if (state.pdfDoc && state.pdfLoadedVersion === version) {
      state.pdfPage = Math.max(1, Math.min(targetPage || 1, state.pdfDoc.numPages));
      renderPdfPage(state.pdfPage);
      updateGuestSyncUI();
      return;
    }

    if (typeof pdfjsLib === 'undefined') {
      showToast('PDF 뷰어를 불러오는 중입니다');
      return;
    }

    pdfjsLib.GlobalWorkerOptions.workerSrc = '/assets/lib/pdf.worker.min.js';
    const url = `/space/file?v=${encodeURIComponent(version)}`;

    pdfjsLib.getDocument(url).promise.then((pdf) => {
      state.pdfDoc = pdf;
      state.pdfLoadedVersion = version;
      state.pdfZoom = 1;
      state.pdfPage = Math.max(1, Math.min(targetPage || 1, pdf.numPages));
      updatePdfZoomLabel();
      renderPdfPage(state.pdfPage);
      updateGuestSyncUI();
    }).catch((err) => {
      console.error('PDF load error:', err);
      showToast('PDF를 불러오는 중 오류가 발생했습니다');
    });
  }

  function renderPdfPage(num) {
    if (!state.pdfDoc) return;
    if (num < 1 || num > state.pdfDoc.numPages) return;

    if (state.pdfRendering) {
      state.pdfPendingPage = num;
      return;
    }

    state.pdfRendering = true;
    dom.pageNum.textContent = `${num} / ${state.pdfDoc.numPages}`;
    dom.prevPageBtn.disabled = num <= 1;
    dom.nextPageBtn.disabled = num >= state.pdfDoc.numPages;

    state.pdfDoc.getPage(num).then((page) => {
      const baseViewport = page.getViewport({ scale: 1 });
      const wrap = dom.pdfScrollWrap;
      const availW = Math.max(300, (wrap ? wrap.clientWidth : window.innerWidth) - 24);
      const availH = Math.max(260, (wrap ? wrap.clientHeight : window.innerHeight - 160) - 16);

      const fitScale = Math.min(availW / baseViewport.width, availH / baseViewport.height);
      const cssScale = Math.max(0.5, fitScale * state.pdfZoom);
      const dpr = Math.min(window.devicePixelRatio || 1, 2);

      let renderScale = cssScale * dpr;
      const maxPixels = 16000000;
      if (baseViewport.width * renderScale * baseViewport.height * renderScale > maxPixels) {
        renderScale = Math.sqrt(maxPixels / (baseViewport.width * baseViewport.height));
      }

      const viewport = page.getViewport({ scale: renderScale });
      const canvas = dom.pdfCanvas;
      const ctx = canvas.getContext('2d', { willReadFrequently: true });

      canvas.width = Math.floor(viewport.width);
      canvas.height = Math.floor(viewport.height);
      canvas.style.width = `${Math.floor(baseViewport.width * cssScale)}px`;
      canvas.style.height = `${Math.floor(baseViewport.height * cssScale)}px`;

      if (state.pdfRenderTask) {
        try { state.pdfRenderTask.cancel(); } catch (_) {}
      }

      const task = page.render({ canvasContext: ctx, viewport });
      state.pdfRenderTask = task;

      return task.promise;
    }).catch((err) => {
      if (err && err.name !== 'RenderingCancelledException') {
        console.error('PDF render error:', err);
      }
    }).finally(() => {
      state.pdfRendering = false;
      state.pdfRenderTask = null;
      if (state.pdfPendingPage !== null) {
        const next = state.pdfPendingPage;
        state.pdfPendingPage = null;
        renderPdfPage(next);
      }
    });
  }

  function changePdfPage(delta) {
    if (!state.pdfDoc) return;
    const next = state.pdfPage + delta;
    if (next < 1 || next > state.pdfDoc.numPages) return;

    state.pdfPage = next;
    renderPdfPage(next);

    if (state.isHost) {
      state.hostPdfPage = next;
      const formData = new FormData();
      formData.append('file_context', String(next));
      fetch('/space/filecontext', {
        method: 'POST',
        body: formData,
      }).catch((err) => console.error('filecontext error:', err));
    } else {
      if (state.followHost && next !== state.hostPdfPage) {
        setFollowHost(false);
        showToast('자유 열람 모드로 전환되었습니다');
      }
      updateGuestSyncUI();
    }
  }

  function updatePdfZoomLabel() {
    if (dom.pdfZoomReset) {
      dom.pdfZoomReset.textContent = `${Math.round(state.pdfZoom * 100)}%`;
    }
  }

  function updateImageZoomLabel() {
    if (dom.imgZoomReset) {
      dom.imgZoomReset.textContent = `${Math.round(state.imgZoom * 100)}%`;
    }
  }

  // =========================================
  // Audio / Video Player & Live Media Sync
  // =========================================
  function loadAudioVideo(status, version, fileName) {
    stopActiveMedia();
    hideAllViewers();

    state.currentFileStatus = status;
    state.currentFileVersion = version;
    state.currentFileName = fileName || (status === FILE_STATUS.AUDIO ? '오디오' : '동영상');

    const isAudio = status === FILE_STATUS.AUDIO;
    const mediaEl = isAudio ? dom.sharedAudio : dom.sharedVideo;
    state.activeMediaEl = mediaEl;

    dom.avCard.classList.toggle('av-card--audio', isAudio);
    dom.audioVisual.hidden = !isAudio;
    if (isAudio) {
      dom.audioFileName.textContent = state.currentFileName;
    }

    mediaEl.hidden = false;
    mediaEl.src = `/space/file?v=${encodeURIComponent(version)}`;
    mediaEl.volume = parseFloat(dom.volumeBar?.value || '1');
    mediaEl.muted = false;
    mediaEl.load();

    dom.avViewer.hidden = false;
    dom.mediaControls.hidden = false;
    if (!state.isHost && dom.guestSyncBar) {
      dom.guestSyncBar.hidden = false;
    }

    updateMediaControlButtons();
    updateGuestSyncUI();

    mediaEl.onloadedmetadata = () => {
      if (Number.isFinite(mediaEl.duration)) {
        dom.progressBar.max = String(mediaEl.duration);
      }
      dom.timeDisplay.textContent = `${formatTime(mediaEl.currentTime)} / ${formatTime(mediaEl.duration)}`;

      if (!state.isHost && state.followHost) {
        applyMediaSyncToGuest(state.hostMediaTime, state.hostMediaPaused);
      }
    };

    mediaEl.ontimeupdate = () => {
      if (Number.isFinite(mediaEl.currentTime)) {
        dom.progressBar.value = String(mediaEl.currentTime);
        dom.timeDisplay.textContent = `${formatTime(mediaEl.currentTime)} / ${formatTime(mediaEl.duration)}`;
      }
      if (state.isHost && !mediaEl.paused) {
        sendMediaSync(false);
      }
    };

    mediaEl.onplay = () => {
      updateMediaControlButtons();
      if (dom.autoplayOverlay) dom.autoplayOverlay.hidden = true;
      if (state.isHost) sendMediaSync(true);
    };

    mediaEl.onpause = () => {
      updateMediaControlButtons();
      if (state.isHost) sendMediaSync(true);
    };

    mediaEl.onended = () => {
      updateMediaControlButtons();
      if (state.isHost) sendMediaSync(true);
    };

    mediaEl.onerror = () => {
      showToast('미디어를 재생할 수 없습니다. 브라우저 미지원 코덱일 수 있습니다.');
    };
  }

  function updateMediaControlButtons() {
    const el = state.activeMediaEl;
    if (!el || !dom.playPauseBtn) return;
    const playing = !el.paused && !el.ended;
    dom.playPauseBtn.textContent = playing ? '일시정지' : '재생';
    if (dom.muteBtn) {
      dom.muteBtn.textContent = el.muted || el.volume === 0 ? '소리 켜기' : '음소거';
    }
    if (!state.isHost) {
      dom.progressBar.disabled = state.followHost;
      dom.playPauseBtn.disabled = state.followHost;
    }
  }

  function sendMediaSync(force) {
    const el = state.activeMediaEl;
    if (!state.isHost || !el) return;
    const now = Date.now();
    if (!force && now - state.lastMediaSyncSentAt < 650) return;
    state.lastMediaSyncSentAt = now;

    const formData = new FormData();
    formData.append('currentTime', String(Number.isFinite(el.currentTime) ? el.currentTime : 0));
    formData.append('isPaused', String(el.paused));
    fetch('/space/mediasync', {
      method: 'POST',
      body: formData,
    }).catch((err) => console.error('Media sync error:', err));
  }

  function applyMediaSyncToGuest(targetTime, isPaused) {
    const el = state.activeMediaEl;
    if (!el) return;

    if (Number.isFinite(targetTime) && Math.abs(el.currentTime - targetTime) > 0.6) {
      try {
        el.currentTime = targetTime;
      } catch (_) {}
    }

    if (isPaused) {
      if (!el.paused) el.pause();
      if (dom.autoplayOverlay) dom.autoplayOverlay.hidden = true;
    } else if (el.paused) {
      const playPromise = el.play();
      if (playPromise && typeof playPromise.catch === 'function') {
        playPromise.catch((err) => {
          if (err && err.name === 'NotAllowedError' && dom.autoplayOverlay) {
            dom.autoplayOverlay.hidden = false;
          }
        });
      }
    }
    updateMediaControlButtons();
  }

  // =========================================
  // Safe Text / Notice / Link Renderer (Zero innerHTML)
  // =========================================
  function appendInlineFormatted(parent, text) {
    const pattern = /(https?:\/\/[^\s<>"']+)|(`[^`]+`)|(\*\*[^*]+\*\*)/g;
    let lastIndex = 0;
    let match;

    while ((match = pattern.exec(text)) !== null) {
      if (match.index > lastIndex) {
        parent.appendChild(document.createTextNode(text.slice(lastIndex, match.index)));
      }
      if (match[1]) {
        const rawUrl = match[1];
        try {
          const parsed = new URL(rawUrl);
          if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
            const a = document.createElement('a');
            a.href = parsed.href;
            a.target = '_blank';
            a.rel = 'noopener noreferrer';
            a.textContent = rawUrl;
            parent.appendChild(a);
          } else {
            parent.appendChild(document.createTextNode(rawUrl));
          }
        } catch (_) {
          parent.appendChild(document.createTextNode(rawUrl));
        }
      } else if (match[2]) {
        const code = document.createElement('code');
        code.textContent = match[2].slice(1, -1);
        parent.appendChild(code);
      } else if (match[3]) {
        const strong = document.createElement('strong');
        strong.textContent = match[3].slice(2, -2);
        parent.appendChild(strong);
      }
      lastIndex = pattern.lastIndex;
    }
    if (lastIndex < text.length) {
      parent.appendChild(document.createTextNode(text.slice(lastIndex)));
    }
  }

  function renderSharedText(title, content) {
    stopActiveMedia();
    hideAllViewers();

    state.currentFileStatus = FILE_STATUS.TEXT;
    state.sharedTextTitle = title || '공유된 텍스트';
    state.sharedTextContent = content || '';

    dom.sharedTextTitle.textContent = state.sharedTextTitle;
    dom.sharedTextBody.textContent = '';

    const lines = state.sharedTextContent.replace(/\r\n/g, '\n').split('\n');
    let inCode = false;
    let codeLines = [];
    let currentList = null;

    const flushList = () => {
      if (currentList) {
        dom.sharedTextBody.appendChild(currentList);
        currentList = null;
      }
    };

    for (const line of lines) {
      if (line.trim().startsWith('```')) {
        flushList();
        if (!inCode) {
          inCode = true;
          codeLines = [];
        } else {
          const pre = document.createElement('pre');
          const code = document.createElement('code');
          code.textContent = codeLines.join('\n');
          pre.appendChild(code);
          dom.sharedTextBody.appendChild(pre);
          inCode = false;
          codeLines = [];
        }
        continue;
      }
      if (inCode) {
        codeLines.push(line);
        continue;
      }

      const trimmed = line.trim();
      if (trimmed === '') {
        flushList();
        continue;
      }
      if (trimmed.startsWith('## ')) {
        flushList();
        const h3 = document.createElement('h3');
        appendInlineFormatted(h3, trimmed.slice(3));
        dom.sharedTextBody.appendChild(h3);
      } else if (trimmed.startsWith('# ')) {
        flushList();
        const h2 = document.createElement('h2');
        appendInlineFormatted(h2, trimmed.slice(2));
        dom.sharedTextBody.appendChild(h2);
      } else if (trimmed.startsWith('- ') || trimmed.startsWith('* ')) {
        if (!currentList) {
          currentList = document.createElement('ul');
        }
        const li = document.createElement('li');
        appendInlineFormatted(li, trimmed.slice(2));
        currentList.appendChild(li);
      } else {
        flushList();
        const p = document.createElement('p');
        appendInlineFormatted(p, line);
        dom.sharedTextBody.appendChild(p);
      }
    }

    if (inCode && codeLines.length > 0) {
      const pre = document.createElement('pre');
      const code = document.createElement('code');
      code.textContent = codeLines.join('\n');
      pre.appendChild(code);
      dom.sharedTextBody.appendChild(pre);
    }
    flushList();

    dom.textViewer.hidden = false;
    dom.textControls.hidden = false;
  }

  // =========================================
  // Guest Sync Toggle
  // =========================================
  function setFollowHost(enabled) {
    state.followHost = Boolean(enabled);
    updateGuestSyncUI();
    updateMediaControlButtons();

    if (state.followHost) {
      if (state.currentFileStatus === FILE_STATUS.PDF && state.pdfDoc && state.pdfPage !== state.hostPdfPage) {
        state.pdfPage = Math.max(1, Math.min(state.hostPdfPage, state.pdfDoc.numPages));
        renderPdfPage(state.pdfPage);
      } else if (state.currentFileStatus === FILE_STATUS.AUDIO || state.currentFileStatus === FILE_STATUS.VIDEO) {
        applyMediaSyncToGuest(state.hostMediaTime, state.hostMediaPaused);
      }
    }
  }

  function updateGuestSyncUI() {
    if (state.isHost || !dom.syncToggleBtn) return;

    dom.syncToggleBtn.setAttribute('aria-pressed', String(state.followHost));
    dom.syncToggleBtn.classList.toggle('btn--active', state.followHost);
    dom.syncToggleBtn.textContent = state.followHost ? '동기화 켜짐' : '자유 열람';

    if (!dom.syncJumpBtn) return;
    if (!state.followHost && state.currentFileStatus === FILE_STATUS.PDF && state.pdfPage !== state.hostPdfPage) {
      dom.syncJumpBtn.textContent = `호스트 ${state.hostPdfPage}p 따라가기`;
      dom.syncJumpBtn.hidden = false;
    } else if (!state.followHost && (state.currentFileStatus === FILE_STATUS.AUDIO || state.currentFileStatus === FILE_STATUS.VIDEO)) {
      dom.syncJumpBtn.textContent = '호스트 위치로 동기화';
      dom.syncJumpBtn.hidden = false;
    } else {
      dom.syncJumpBtn.hidden = true;
    }
  }

  // =========================================
  // Chat Panel & Floating Captions (IME-Safe)
  // =========================================
  function isMobileViewport() {
    return window.matchMedia('(max-width: 860px), (pointer: coarse)').matches;
  }

  function syncVisualViewport() {
    const vv = window.visualViewport;
    if (!vv) return;
    const height = Math.round(vv.height);
    const offsetTop = Math.round(vv.offsetTop);
    document.documentElement.style.setProperty('--vvh', `${height}px`);
    document.documentElement.style.setProperty('--vv-top', `${offsetTop}px`);

    const keyboardOpen = window.innerHeight - vv.height > 120;
    document.body.classList.toggle('keyboard-open', keyboardOpen);

    if (state.chatOpen && dom.chatList && keyboardOpen) {
      requestAnimationFrame(() => {
        dom.chatList.scrollTop = dom.chatList.scrollHeight;
      });
    }
  }

  function setupMobileViewportSync() {
    if (!window.visualViewport) return;
    syncVisualViewport();
    window.visualViewport.addEventListener('resize', syncVisualViewport);
    window.visualViewport.addEventListener('scroll', syncVisualViewport);
    dom.commentInput?.addEventListener('focus', () => {
      setTimeout(syncVisualViewport, 120);
      setTimeout(syncVisualViewport, 350);
    });
    dom.commentInput?.addEventListener('blur', () => {
      setTimeout(syncVisualViewport, 120);
    });
  }

  // Show only the overflow actions relevant to the currently displayed content type
  function updateContextActions() {
    const wrap = qs('context-actions');
    if (!wrap) return;
    const s = state.currentFileStatus;
    let ctx = '';
    if (s === FILE_STATUS.PDF) ctx = 'pdf';
    else if (s === FILE_STATUS.IMAGE) ctx = 'image';
    else if (s === FILE_STATUS.AUDIO || s === FILE_STATUS.VIDEO) ctx = 'media';

    let any = false;
    wrap.querySelectorAll('[data-ctx]').forEach((el) => {
      const show = ctx !== '' && el.dataset.ctx.split(' ').includes(ctx);
      el.hidden = !show;
      if (show) any = true;
    });
    wrap.hidden = !any;
  }

  function hidePopoverEl(el) {
    if (!el) return;
    if (typeof el.hidePopover === 'function') {
      try {
        if (el.matches(':popover-open')) el.hidePopover();
      } catch (_) {}
    } else {
      el.classList.remove('is-open');
    }
  }

  function setupMobilePopovers() {
    const hasNativePopover = Object.hasOwn(HTMLElement.prototype, 'popover');

    if (!hasNativePopover) {
      document.querySelectorAll('[popovertarget]').forEach((trigger) => {
        const targetId = trigger.getAttribute('popovertarget');
        const target = targetId ? qs(targetId) : null;
        if (!target) return;
        trigger.addEventListener('click', (e) => {
          e.stopPropagation();
          const willOpen = !target.classList.contains('is-open');
          document.querySelectorAll('[popover].is-open').forEach((p) => p.classList.remove('is-open'));
          target.classList.toggle('is-open', willOpen);
        });
      });

      document.addEventListener('click', (e) => {
        document.querySelectorAll('[popover].is-open').forEach((p) => {
          if (!p.contains(e.target)) p.classList.remove('is-open');
        });
      });

      document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape') {
          document.querySelectorAll('[popover].is-open').forEach((p) => p.classList.remove('is-open'));
        }
      });
    }

    const mobileFsBtn = qs('mobile-fullscreen-btn');
    if (mobileFsBtn && !document.fullscreenEnabled) {
      mobileFsBtn.hidden = true;
    }

    document.querySelectorAll('[data-proxy-click]').forEach((btn) => {
      btn.addEventListener('click', () => {
        if (!btn.hasAttribute('data-keep-open')) {
          hidePopoverEl(btn.closest('[popover]'));
        }
        const target = qs(btn.dataset.proxyClick);
        target?.click();
      });
    });

    qs('more-menu-btn')?.addEventListener('click', updateContextActions);
  }

  function setChatOpen(open) {
    state.chatOpen = Boolean(open);
    document.body.classList.toggle('chat-open', state.chatOpen);
    dom.chatToggleBtn.setAttribute('aria-expanded', String(state.chatOpen));
    if (state.chatOpen) {
      state.unreadCount = 0;
      dom.chatUnreadBadge.hidden = true;
      syncVisualViewport();
      dom.chatList.scrollTop = dom.chatList.scrollHeight;
      if (dom.commentInput && !isMobileViewport()) {
        dom.commentInput.focus({ preventScroll: true });
      }
    }
    if (state.currentFileStatus === FILE_STATUS.PDF && state.pdfDoc) {
      setTimeout(() => renderPdfPage(state.pdfPage), 60);
    }
  }

  function updateFloatingToggleUI() {
    if (!dom.floatingToggleBtn) return;
    dom.floatingToggleBtn.setAttribute('aria-pressed', String(state.floatingCaptions));
    dom.floatingToggleBtn.textContent = state.floatingCaptions ? '자막 켜짐' : '자막 꺼짐';
  }

  function hydrateChatHistory(chats) {
    state.seenChatIds.clear();
    dom.chatList.innerHTML = '';
    if (!chats || chats.length === 0) {
      dom.chatList.appendChild(dom.chatEmpty);
      dom.chatEmpty.hidden = false;
      return;
    }
    dom.chatEmpty.hidden = true;
    for (const chat of chats) {
      appendChatItem(chat, false);
    }
    dom.chatList.scrollTop = dom.chatList.scrollHeight;
  }

  function appendChatItem(chat, isLive) {
    if (!chat || !chat.Sp_c_content) return;
    if (chat.Sp_c_id && state.seenChatIds.has(chat.Sp_c_id)) {
      return;
    }
    if (chat.Sp_c_id) {
      state.seenChatIds.add(chat.Sp_c_id);
    }

    if (dom.chatEmpty) dom.chatEmpty.hidden = true;

    const wasNearBottom =
      dom.chatList.scrollHeight - dom.chatList.scrollTop - dom.chatList.clientHeight < 60;

    const item = document.createElement('div');
    item.className = 'chat-item' + (chat.Sp_c_is_host ? ' chat-item--host' : '');

    const meta = document.createElement('div');
    meta.className = 'chat-item__meta';

    const nameSpan = document.createElement('span');
    nameSpan.className = 'chat-item__name';
    nameSpan.textContent = chat.Sp_c_guestname || '익명';
    meta.appendChild(nameSpan);

    if (chat.Sp_c_is_host) {
      const badge = document.createElement('span');
      badge.className = 'host-badge';
      badge.textContent = 'host';
      meta.appendChild(badge);
    }

    const formattedTime = formatChatTimestamp(chat.Sp_c_timestamp);
    if (formattedTime) {
      const timeSpan = document.createElement('span');
      timeSpan.className = 'chat-item__time';
      timeSpan.textContent = formattedTime;
      meta.appendChild(timeSpan);
    }

    const body = document.createElement('p');
    body.className = 'chat-item__text';
    body.textContent = chat.Sp_c_content;

    item.appendChild(meta);
    item.appendChild(body);
    dom.chatList.appendChild(item);

    if (wasNearBottom || !isLive) {
      dom.chatList.scrollTop = dom.chatList.scrollHeight;
    }

    if (isLive) {
      if (!state.chatOpen) {
        state.unreadCount++;
        dom.chatUnreadBadge.textContent = state.unreadCount > 99 ? '99+' : String(state.unreadCount);
        dom.chatUnreadBadge.hidden = false;
      }
      if (state.floatingCaptions) {
        spawnFloatingCaption(chat.Sp_c_guestname, chat.Sp_c_content);
      }
    }
  }

  function spawnFloatingCaption(author, text) {
    if (!dom.floatingChatLayer) return;
    while (dom.floatingChatLayer.children.length >= 5) {
      dom.floatingChatLayer.firstElementChild.remove();
    }
    const pill = document.createElement('div');
    pill.className = 'floating-message';

    if (author) {
      const authorEl = document.createElement('span');
      authorEl.className = 'floating-message__author';
      authorEl.textContent = author;
      pill.appendChild(authorEl);
    }
    pill.appendChild(document.createTextNode(text));
    dom.floatingChatLayer.appendChild(pill);

    setTimeout(() => pill.remove(), 7600);
  }

  async function submitChatForm(e) {
    e.preventDefault();
    const text = dom.commentInput.value.trim();
    if (!text) return;

    dom.commentSubmitBtn.disabled = true;
    dom.commentSubmitBtn.setAttribute('aria-busy', 'true');

    const formData = new FormData();
    formData.append('chat', text);

    try {
      const res = await fetch('/space/addcomment', {
        method: 'POST',
        body: formData,
      });
      if (!res.ok) {
        const err = await res.json().catch(() => ({}));
        showToast(err.error || '메시지 전송에 실패했습니다');
      } else {
        dom.commentInput.value = '';
      }
    } catch (err) {
      console.error('Chat submit error:', err);
      showToast('네트워크 오류로 메시지를 보내지 못했습니다');
    } finally {
      dom.commentSubmitBtn.disabled = false;
      dom.commentSubmitBtn.removeAttribute('aria-busy');
      dom.commentInput.focus();
    }
  }

  // =========================================
  // Emoji Reactions
  // =========================================
  function sendEmoji(emojiChar) {
    const formData = new FormData();
    formData.append('emoji', emojiChar);
    fetch('/space/addemoji', {
      method: 'POST',
      body: formData,
    }).catch((err) => console.error('Emoji error:', err));
  }

  function spawnFloatingEmoji(emojiChar) {
    if (!dom.floatingEmojiLayer) return;
    const el = document.createElement('div');
    el.className = 'floating-emoji';
    el.textContent = emojiChar;
    el.style.right = `${Math.random() * 20 + 6}%`;
    el.style.setProperty('--x-drift', `${(Math.random() - 0.5) * 60}px`);
    dom.floatingEmojiLayer.appendChild(el);
    setTimeout(() => el.remove(), 2900);
  }

  // =========================================
  // Host File Upload (All Extensions + Drag & Drop + XHR Progress)
  // =========================================
  function selectUploadFile(file) {
    if (!file) return;
    if (file.size === 0) {
      showToast('비어 있는 파일은 업로드할 수 없습니다');
      return;
    }
    const maxBytes = state.maxUploadMB * 1024 * 1024;
    if (file.size > maxBytes) {
      showToast(`파일 크기가 최대 허용 용량(${state.maxUploadMB}MB)을 초과했습니다`);
      return;
    }

    state.selectedFile = file;
    dom.selectedFileName.textContent = file.name;
    dom.selectedFileSize.textContent = formatBytes(file.size);
    dom.selectedFileInfo.hidden = false;
    dom.uploadButton.disabled = false;
  }

  function uploadSelectedFile(autoClose) {
    const file = state.selectedFile;
    if (!file) return;

    const formData = new FormData();
    formData.append('file', file);

    const xhr = new XMLHttpRequest();
    state.activeUploadXHR = xhr;

    dom.uploadButton.disabled = true;
    dom.uploadButton.textContent = '업로드 중...';
    dom.uploadCancelBtn.hidden = false;
    dom.uploadProgressWrap.hidden = false;
    dom.uploadProgressBar.value = 0;
    dom.uploadProgressPct.textContent = '0%';
    dom.uploadProgressLabel.textContent = '파일 전송 중...';

    xhr.upload.onprogress = (ev) => {
      if (ev.lengthComputable) {
        const pct = Math.min(100, Math.round((ev.loaded / ev.total) * 100));
        dom.uploadProgressBar.value = pct;
        dom.uploadProgressPct.textContent = `${pct}%`;
        if (pct === 100) {
          dom.uploadProgressLabel.textContent = '서버 처리 중...';
        }
      }
    };

    xhr.onload = () => {
      resetUploadUI();
      if (xhr.status >= 200 && xhr.status < 300) {
        try {
          const resp = JSON.parse(xhr.responseText);
          if (resp.success) {
            state.selectedFile = null;
            dom.selectedFileInfo.hidden = true;
            dom.fileInput.value = '';
            dom.uploadButton.disabled = true;
            if (autoClose !== false && dom.shareDialog && dom.shareDialog.open) {
              dom.shareDialog.close();
            }
            showToast('파일 공유가 시작되었습니다');
            return;
          }
        } catch (_) {}
      }
      let errMsg = '업로드에 실패했습니다';
      try {
        const parsed = JSON.parse(xhr.responseText);
        if (parsed.error) errMsg = parsed.error;
      } catch (_) {}
      showToast(errMsg);
    };

    xhr.onerror = () => {
      resetUploadUI();
      showToast('네트워크 오류로 업로드에 실패했습니다');
    };

    xhr.onabort = () => {
      resetUploadUI();
      showToast('업로드가 취소되었습니다');
    };

    xhr.open('POST', '/space/addfile', true);
    xhr.send(formData);
  }

  function resetUploadUI() {
    state.activeUploadXHR = null;
    dom.uploadButton.textContent = '업로드 및 공유';
    dom.uploadButton.disabled = !state.selectedFile;
    dom.uploadCancelBtn.hidden = true;
    dom.uploadProgressWrap.hidden = true;
  }

  function openShareModal(initialTab) {
    if (!dom.shareDialog) return;
    switchShareTab(initialTab || 'file');
    if (!dom.shareDialog.open) {
      dom.shareDialog.showModal();
    }
  }

  function switchShareTab(tabName) {
    const isFile = tabName === 'file';
    const tabFile = qs('tab-file');
    const tabText = qs('tab-text');
    const panelFile = qs('panel-file');
    const panelText = qs('panel-text');
    if (!tabFile || !tabText) return;

    tabFile.setAttribute('aria-selected', String(isFile));
    tabText.setAttribute('aria-selected', String(!isFile));
    panelFile.hidden = !isFile;
    panelText.hidden = isFile;
  }

  // =========================================
  // Host Text Share, Export, & Close Space
  // =========================================
  async function submitTextShare(e) {
    e.preventDefault();
    const title = dom.textTitleInput.value.trim();
    const content = dom.textContentInput.value.trim();
    if (!content) {
      showToast('공유할 내용을 입력해주세요');
      return;
    }

    dom.textShareButton.disabled = true;
    dom.textShareButton.textContent = '공유 중...';

    const formData = new FormData();
    formData.append('title', title);
    formData.append('content', content);

    try {
      const res = await fetch('/space/addtext', {
        method: 'POST',
        body: formData,
      });
      const data = await res.json().catch(() => ({}));
      if (res.ok && data.success) {
        if (dom.shareDialog && dom.shareDialog.open) {
          dom.shareDialog.close();
        }
        showToast('텍스트가 실시간 화면에 공유되었습니다');
      } else {
        showToast(data.error || '텍스트 공유에 실패했습니다');
      }
    } catch (err) {
      console.error('Text share error:', err);
      showToast('네트워크 오류로 공유에 실패했습니다');
    } finally {
      dom.textShareButton.disabled = false;
      dom.textShareButton.textContent = '실시간 화면에 표시';
    }
  }

  async function exportSpaceData(format) {
    try {
      const res = await fetch(`/space/export?format=${encodeURIComponent(format)}`, {
        method: 'GET',
      });
      if (!res.ok) throw new Error('Export failed');
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `cciicc_${state.spaceId}_record.${format}`;
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
      if (dom.exportDialog && dom.exportDialog.open) {
        dom.exportDialog.close();
      }
      showToast('기록 다운로드가 완료되었습니다');
    } catch (err) {
      console.error('Export error:', err);
      showToast('기록 다운로드에 실패했습니다');
    }
  }

  async function closeSpaceRequest() {
    try {
      const res = await fetch('/space/close', {
        method: 'POST',
      });
      if (res.ok) {
        state.spaceClosed = true;
        window.location.href = '/';
      } else {
        showToast('space 종료에 실패했습니다');
      }
    } catch (err) {
      console.error('Close space error:', err);
      showToast('네트워크 오류로 space 종료에 실패했습니다');
    }
  }

  // =========================================
  // Event Binding
  // =========================================
  function bindEvents() {
    const joinUrl = `${state.baseUrl}/${state.spaceId}`;

    qs('copy-link-btn')?.addEventListener('click', async () => {
      const ok = await copyText(joinUrl, '초대 링크가 복사되었습니다');
      if (ok && dom.copyLinkLabel) {
        dom.copyLinkLabel.textContent = '복사됨';
        clearTimeout(state.copyResetTimer);
        state.copyResetTimer = setTimeout(() => {
          dom.copyLinkLabel.textContent = '복사';
        }, 1500);
      }
    });

    qs('qr-copy-link-btn')?.addEventListener('click', () => {
      copyText(joinUrl, '초대 링크가 복사되었습니다');
    });

    qs('qr-open-btn')?.addEventListener('click', () => {
      if (dom.qrDialog && !dom.qrDialog.open) dom.qrDialog.showModal();
    });

    qs('fullscreen-btn')?.addEventListener('click', () => {
      if (!document.fullscreenElement) {
        document.documentElement.requestFullscreen?.().catch(() => {});
      } else {
        document.exitFullscreen?.().catch(() => {});
      }
    });

    document.addEventListener('fullscreenchange', () => {
      const label = document.fullscreenElement ? '창 모드' : '전체화면';
      const btn = qs('fullscreen-btn');
      if (btn) btn.textContent = label;
      const mobileBtn = qs('mobile-fullscreen-btn');
      if (mobileBtn) mobileBtn.textContent = label;
    });

    // Chat Panel
    dom.chatToggleBtn?.addEventListener('click', () => setChatOpen(!state.chatOpen));
    dom.chatCloseBtn?.addEventListener('click', () => setChatOpen(false));

    updateFloatingToggleUI();
    dom.floatingToggleBtn?.addEventListener('click', () => {
      state.floatingCaptions = !state.floatingCaptions;
      try {
        localStorage.setItem('cciicc-floating-captions', String(state.floatingCaptions));
      } catch (_) {}
      updateFloatingToggleUI();
      showToast(state.floatingCaptions ? '플로팅 자막을 켰습니다' : '플로팅 자막을 껐습니다');
    });

    // IME-safe Enter-to-submit
    dom.commentInput?.addEventListener('keydown', (event) => {
      if (event.key === 'Enter') {
        event.preventDefault();
        if (event.isComposing || event.keyCode === 229) {
          return;
        }
        dom.commentForm.requestSubmit();
      }
    });
    dom.commentForm?.addEventListener('submit', submitChatForm);

    // Emoji buttons
    document.querySelectorAll('.emoji-btn[data-emoji]').forEach((btn) => {
      btn.addEventListener('click', () => sendEmoji(btn.dataset.emoji));
    });

    // PDF Controls
    dom.prevPageBtn?.addEventListener('click', () => changePdfPage(-1));
    dom.nextPageBtn?.addEventListener('click', () => changePdfPage(1));
    dom.pdfZoomOut?.addEventListener('click', () => {
      state.pdfZoom = Math.max(0.5, Number((state.pdfZoom - 0.25).toFixed(2)));
      updatePdfZoomLabel();
      renderPdfPage(state.pdfPage);
    });
    dom.pdfZoomIn?.addEventListener('click', () => {
      state.pdfZoom = Math.min(3, Number((state.pdfZoom + 0.25).toFixed(2)));
      updatePdfZoomLabel();
      renderPdfPage(state.pdfPage);
    });
    dom.pdfZoomReset?.addEventListener('click', () => {
      state.pdfZoom = 1;
      updatePdfZoomLabel();
      renderPdfPage(state.pdfPage);
    });

    // Image Zoom
    dom.imgZoomOut?.addEventListener('click', () => {
      state.imgZoom = Math.max(0.5, Number((state.imgZoom - 0.25).toFixed(2)));
      dom.sharedImage.style.transform = `scale(${state.imgZoom})`;
      updateImageZoomLabel();
    });
    dom.imgZoomIn?.addEventListener('click', () => {
      state.imgZoom = Math.min(3, Number((state.imgZoom + 0.25).toFixed(2)));
      dom.sharedImage.style.transform = `scale(${state.imgZoom})`;
      updateImageZoomLabel();
    });
    dom.imgZoomReset?.addEventListener('click', () => {
      state.imgZoom = 1;
      dom.sharedImage.style.transform = 'scale(1)';
      updateImageZoomLabel();
    });

    // Media Controls
    dom.playPauseBtn?.addEventListener('click', () => {
      const el = state.activeMediaEl;
      if (!el) return;
      if (!state.isHost && state.followHost) return;
      if (el.paused) {
        el.play().catch(() => {});
      } else {
        el.pause();
      }
    });

    dom.progressBar?.addEventListener('input', () => {
      const el = state.activeMediaEl;
      if (!el) return;
      if (!state.isHost && state.followHost) return;
      el.currentTime = parseFloat(dom.progressBar.value) || 0;
      if (state.isHost) sendMediaSync(true);
    });

    dom.muteBtn?.addEventListener('click', () => {
      const el = state.activeMediaEl;
      if (!el) return;
      el.muted = !el.muted;
      updateMediaControlButtons();
    });

    dom.volumeBar?.addEventListener('input', () => {
      const el = state.activeMediaEl;
      if (!el) return;
      el.volume = parseFloat(dom.volumeBar.value);
      el.muted = el.volume === 0;
      updateMediaControlButtons();
    });

    dom.autoplayUnlockBtn?.addEventListener('click', () => {
      if (dom.autoplayOverlay) dom.autoplayOverlay.hidden = true;
      applyMediaSyncToGuest(state.hostMediaTime, state.hostMediaPaused);
    });

    // Text Viewer Controls
    qs('copy-text-btn')?.addEventListener('click', () => {
      const combined = state.sharedTextTitle
        ? `${state.sharedTextTitle}\n\n${state.sharedTextContent}`
        : state.sharedTextContent;
      copyText(combined, '공유된 텍스트를 복사했습니다');
    });

    dom.textSizeDown?.addEventListener('click', () => {
      state.textFontSize = Math.max(0.85, Number((state.textFontSize - 0.1).toFixed(2)));
      document.documentElement.style.setProperty('--shared-text-size', `${state.textFontSize}rem`);
    });

    dom.textSizeUp?.addEventListener('click', () => {
      state.textFontSize = Math.min(1.8, Number((state.textFontSize + 0.1).toFixed(2)));
      document.documentElement.style.setProperty('--shared-text-size', `${state.textFontSize}rem`);
    });

    // Guest Sync Controls
    dom.syncToggleBtn?.addEventListener('click', () => {
      setFollowHost(!state.followHost);
      showToast(state.followHost ? '호스트 화면 동기화를 켰습니다' : '자유 열람 모드로 전환했습니다');
    });

    dom.syncJumpBtn?.addEventListener('click', () => {
      setFollowHost(true);
      showToast('호스트 화면으로 이동했습니다');
    });

    // Host-Only Controls
    if (state.isHost) {
      qs('share-open-btn')?.addEventListener('click', () => openShareModal('file'));
      qs('empty-upload-btn')?.addEventListener('click', () => openShareModal('file'));
      qs('empty-text-btn')?.addEventListener('click', () => openShareModal('text'));
      qs('download-replace-btn')?.addEventListener('click', () => openShareModal('file'));
      qs('edit-text-btn')?.addEventListener('click', () => {
        if (dom.textTitleInput) dom.textTitleInput.value = state.sharedTextTitle;
        if (dom.textContentInput) dom.textContentInput.value = state.sharedTextContent;
        openShareModal('text');
      });

      qs('tab-file')?.addEventListener('click', () => switchShareTab('file'));
      qs('tab-text')?.addEventListener('click', () => switchShareTab('text'));

      dom.fileInput?.addEventListener('change', (e) => {
        if (e.target.files && e.target.files[0]) {
          selectUploadFile(e.target.files[0]);
        }
      });

      dom.fileDropzone?.addEventListener('dragover', (e) => {
        e.preventDefault();
        dom.fileDropzone.classList.add('is-dragover');
      });
      dom.fileDropzone?.addEventListener('dragleave', () => {
        dom.fileDropzone.classList.remove('is-dragover');
      });
      dom.fileDropzone?.addEventListener('drop', (e) => {
        e.preventDefault();
        dom.fileDropzone.classList.remove('is-dragover');
        if (e.dataTransfer?.files?.[0]) {
          selectUploadFile(e.dataTransfer.files[0]);
        }
      });

      dom.uploadButton?.addEventListener('click', () => uploadSelectedFile(true));
      dom.uploadCancelBtn?.addEventListener('click', () => {
        if (state.activeUploadXHR) state.activeUploadXHR.abort();
      });

      dom.textShareForm?.addEventListener('submit', submitTextShare);

      qs('export-open-btn')?.addEventListener('click', () => {
        if (dom.exportDialog && !dom.exportDialog.open) dom.exportDialog.showModal();
      });
      document.querySelectorAll('[data-export-format]').forEach((btn) => {
        btn.addEventListener('click', () => exportSpaceData(btn.dataset.exportFormat));
      });

      qs('close-space-open-btn')?.addEventListener('click', () => {
        if (dom.closeSpaceDialog && !dom.closeSpaceDialog.open) dom.closeSpaceDialog.showModal();
      });

      // Global window drag-and-drop
      let dragDepth = 0;
      window.addEventListener('dragenter', (e) => {
        if (e.dataTransfer && Array.from(e.dataTransfer.types).includes('Files')) {
          dragDepth++;
          if (dom.globalDropOverlay) dom.globalDropOverlay.hidden = false;
        }
      });
      window.addEventListener('dragover', (e) => {
        if (e.dataTransfer && Array.from(e.dataTransfer.types).includes('Files')) {
          e.preventDefault();
        }
      });
      window.addEventListener('dragleave', () => {
        dragDepth = Math.max(0, dragDepth - 1);
        if (dragDepth === 0 && dom.globalDropOverlay) {
          dom.globalDropOverlay.hidden = true;
        }
      });
      window.addEventListener('drop', (e) => {
        dragDepth = 0;
        if (dom.globalDropOverlay) dom.globalDropOverlay.hidden = true;
        if (e.dataTransfer?.files?.[0]) {
          e.preventDefault();
          selectUploadFile(e.dataTransfer.files[0]);
          if (state.selectedFile) {
            openShareModal('file');
            uploadSelectedFile(true);
          }
        }
      });
    }

    // Keyboard shortcuts
    document.addEventListener('keydown', (e) => {
      const tag = document.activeElement?.tagName;
      if (tag === 'INPUT' || tag === 'TEXTAREA' || document.querySelector('dialog[open]')) {
        return;
      }
      if (state.currentFileStatus === FILE_STATUS.PDF) {
        if (e.key === 'ArrowLeft' || e.key === 'PageUp') {
          e.preventDefault();
          changePdfPage(-1);
        } else if (e.key === 'ArrowRight' || e.key === 'PageDown' || e.key === ' ') {
          e.preventDefault();
          changePdfPage(1);
        }
      }
      if (e.key === 'f' || e.key === 'F') {
        e.preventDefault();
        qs('fullscreen-btn')?.click();
      }
    });

    let resizeTimer = null;
    window.addEventListener('resize', () => {
      if (state.currentFileStatus === FILE_STATUS.PDF && state.pdfDoc) {
        clearTimeout(resizeTimer);
        resizeTimer = setTimeout(() => renderPdfPage(state.pdfPage), 180);
      }
    });
  }

  document.addEventListener('DOMContentLoaded', () => {
    initDom();
    setupDialogFallbacks();
    setupMobileViewportSync();
    setupMobilePopovers();
    bindEvents();
    connectWebSocket();
  });
})();
