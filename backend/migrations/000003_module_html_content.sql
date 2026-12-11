-- Migration 000003: Add rich HTML / text learning content column to course_modules and module_content_versions

ALTER TABLE course_modules
    ADD COLUMN IF NOT EXISTS content_html TEXT NOT NULL DEFAULT '';

ALTER TABLE module_content_versions
    ADD COLUMN IF NOT EXISTS content_html TEXT NOT NULL DEFAULT '';

UPDATE course_modules
SET content_html = '<h2>Web Architecture &amp; HTTP Foundations</h2><p>Modern web engineering relies on stateless request/response semantics over HTTP/HTTPS, clean separation between browser presentation and server-side authorization, and hardened security headers.</p><h3>Key Concepts</h3><ul><li><strong>HTTP Methods &amp; Status Codes:</strong> Use <code>GET</code> safely for reads, <code>POST</code>/<code>PATCH</code> for state changes, and explicit <code>401</code>/<code>403</code> boundaries.</li><li><strong>Browser Security Headers:</strong> Enforce <code>X-Content-Type-Options: nosniff</code>, strict CORS origin allowlists, and <code>HttpOnly</code> session cookies.</li></ul><blockquote><strong>Practice Tip:</strong> Inspect network headers in DevTools to verify cookies never appear in <code>localStorage</code>.</blockquote>'
WHERE id = '44444444-4444-4444-4444-444444444401' AND content_html = '';

UPDATE course_modules
SET content_html = '<h2>TypeScript &amp; Component Engineering</h2><p>Strong static typing prevents entire classes of runtime UI bugs by enforcing API response contracts at compile time.</p><h3>Core Practices</h3><ul><li>Model domain entities cleanly in <code>src/types/</code>.</li><li>Isolate layout shells by role (<code>PublicLayout</code>, <code>StudentLayout</code>, <code>EvaluatorLayout</code>, <code>AdminLayout</code>).</li><li>Always render explicit loading, empty, error, and unauthorized UI states.</li></ul>'
WHERE id = '44444444-4444-4444-4444-444444444402' AND content_html = '';

UPDATE course_modules
SET content_html = '<h2>Go Services, Argon2id Auth &amp; PostgreSQL</h2><p>Backend authorization is the true security boundary. Every protected endpoint must verify the server-side session hash and enforce role and track ownership.</p><h3>Checklist</h3><ol><li>Hash passwords with <strong>Argon2id</strong> and store only SHA-256 session token hashes.</li><li>Use parameterized SQL queries and database transactions for financial and grading integrity.</li></ol>'
WHERE id = '44444444-4444-4444-4444-444444444403' AND content_html = '';
