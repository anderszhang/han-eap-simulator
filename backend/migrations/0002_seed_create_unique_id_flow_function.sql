INSERT INTO flow_function (
    name,
    description,
    params,
    script,
    script_js,
    scope,
    flow_id,
    user_id
)
SELECT
    'CreateUniqueID',
    'Create a unique ID by concatenating a prefix with current timestamp formatted as YYYYMMDDHHmmss.',
    '["prefix"]',
    'function main(params) {
  const prefix: string = params.prefix || "";
  const timestamp: string = GoUtils.formatDate(Date.now(), "YYYYMMDDHHmmss");
  return prefix + timestamp;
}',
    'function main(params) {
  const prefix = params.prefix || "";
  const timestamp = GoUtils.formatDate(Date.now(), "YYYYMMDDHHmmss");
  return prefix + timestamp;
}',
    'global',
    NULL,
    1
WHERE NOT EXISTS (
    SELECT 1 FROM flow_function WHERE name = 'CreateUniqueID' AND scope = 'global'
);
