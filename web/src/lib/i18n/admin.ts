// Registers the admin dictionary. Import this for its side effect from any route
// chunk that renders admin copy (`/admin/**`, `/login`); the kiosk must never
// import it, which is what keeps ~440 admin strings out of the kiosk bundle.
import enAdmin from './messages/en.admin';
import zhCNAdmin from './messages/zh-CN.admin';
import { registerAdminMessages } from './state.svelte.js';

registerAdminMessages({ en: enAdmin, 'zh-CN': zhCNAdmin });
