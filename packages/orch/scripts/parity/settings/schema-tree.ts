import { call, printCalls } from "../calls.ts";
import {
  SETTINGS_JSON_SCHEMA,
  pinnedSchemaValue,
  schemaKeyPaths,
  schemaNode,
} from "../../../src/settings/schema-tree.ts";

printCalls([
  call("SETTINGS_JSON_SCHEMA", () => SETTINGS_JSON_SCHEMA),
  call("SchemaNode", schemaNode, "runtime"),
  call("SchemaNode", schemaNode, "notify.webhook.url"),
  call("SchemaNode", schemaNode, "unknown.key"),
  call("SchemaNode", schemaNode, ""),
  call("SchemaKeyPaths", schemaKeyPaths),
  call("SchemaKeyPaths", schemaKeyPaths),
  call("SchemaKeyPaths", schemaKeyPaths),
  call("SchemaKeyPaths", schemaKeyPaths),
  call("PinnedSchemaValue", pinnedSchemaValue, "schemaVersion"),
  call("PinnedSchemaValue", pinnedSchemaValue, "runtime"),
  call("PinnedSchemaValue", pinnedSchemaValue, "defaults.thinking"),
  call("PinnedSchemaValue", pinnedSchemaValue, "unknown.key"),
]);
