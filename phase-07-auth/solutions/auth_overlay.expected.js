/* Expected Phase 07 auth overlay implementation. */
(function () {
  const TOKEN_KEY = 'phase07.accessToken';
  const WORKSPACE_KEY = 'phase07.workspaceId';
  const DEFAULT_WORKSPACE = 'ws-acme';
  const USER_CLIENT_ID = '11111111-2222-4333-8444-555555555555';

  const originalFetch = window.fetch.bind(window);

  window.fetch = async function phase07Fetch(input, init) {
    const requestURL = typeof input === 'string' ? input : input.url;
    const target = new URL(requestURL, window.location.origin);
    const nextInit = Object.assign({}, init || {});
    const headers = new Headers(nextInit.headers || {});

    if (target.origin === window.location.origin && target.pathname.startsWith('/api/')) {
      const token = sessionStorage.getItem(TOKEN_KEY);
      if (token) {
        headers.set('Authorization', 'Bearer ' + token);
      }
      headers.set('X-Workspace-ID', sessionStorage.getItem(WORKSPACE_KEY) || DEFAULT_WORKSPACE);
      nextInit.headers = headers;
    }

    return originalFetch(input, nextInit);
  };

  async function loginDemoUser(username) {
    const form = new URLSearchParams();
    form.set('grant_type', 'password');
    form.set('username', username);
    form.set('password', 'demo');
    form.set('client_id', USER_CLIENT_ID);
    form.set('scope', 'openid profile offline_access');

    const res = await originalFetch('/iam/oauth/token', {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
      body: form.toString(),
    });
    const body = await res.json();
    if (!res.ok || !body.access_token) {
      throw new Error(body.error || 'token endpoint failed');
    }
    sessionStorage.setItem(TOKEN_KEY, body.access_token);
    sessionStorage.setItem('phase07.userName', body.name || username);
    sessionStorage.setItem(WORKSPACE_KEY, sessionStorage.getItem(WORKSPACE_KEY) || DEFAULT_WORKSPACE);
    window.location.reload();
  }

  function logoutDemoUser() {
    sessionStorage.removeItem(TOKEN_KEY);
    window.location.reload();
  }

  function alignLegacyUserChip() {
    if (!sessionStorage.getItem(TOKEN_KEY)) return;

    const displayName = sessionStorage.getItem('phase07.userName') || 'IAM demo user';
    const avatar = document.querySelector('.user-chip .avatar');
    const userName = document.querySelector('.user-chip .user-name');
    const userRole = document.querySelector('.user-chip .user-role');

    if (avatar) avatar.textContent = displayName.split(' ').map(function (p) { return p[0]; }).join('').toUpperCase().slice(0, 2);
    if (userName) userName.textContent = displayName;
    if (userRole) userRole.textContent = 'IAM demo user';
  }

  function installControls() {
    const topRight = document.querySelector('.top-right');
    if (!topRight || document.getElementById('phase07-auth-controls')) return;

    alignLegacyUserChip();

    if (!sessionStorage.getItem(WORKSPACE_KEY)) {
      sessionStorage.setItem(WORKSPACE_KEY, DEFAULT_WORKSPACE);
    }

    const box = document.createElement('span');
    box.id = 'phase07-auth-controls';
    box.style.display = 'inline-flex';
    box.style.gap = '8px';
    box.style.alignItems = 'center';
    box.style.marginRight = '12px';

    const status = document.createElement('small');
    status.textContent = sessionStorage.getItem(TOKEN_KEY) ? 'IAM demo: autenticato' : 'IAM demo: non autenticato';

    const mkLogin = function (username, label) {
      const btn = document.createElement('button');
      btn.className = 'btn btn-sm';
      btn.textContent = label;
      btn.addEventListener('click', function () {
        loginDemoUser(username).catch(function (err) {
          window.alert('Login demo fallito: ' + err.message);
        });
      });
      return btn;
    };

    const logout = document.createElement('button');
    logout.className = 'btn btn-sm';
    logout.textContent = 'Logout';
    logout.addEventListener('click', logoutDemoUser);

    box.appendChild(status);
    box.appendChild(mkLogin('alice', 'Login Alice'));
    box.appendChild(mkLogin('bob', 'Login Bob'));
    box.appendChild(logout);
    topRight.prepend(box);
  }

  document.addEventListener('DOMContentLoaded', installControls);
})();
