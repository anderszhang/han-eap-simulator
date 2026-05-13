UPDATE flow_step
SET config = replace(config, '"targetStepIdx":0', '"targetStepIdx":1')
WHERE type = 'receive'
  AND name = 'ReceiveCarrierIDWFH'
  AND config LIKE '%"targetStepIdx":0%';

UPDATE flow_step
SET config = replace(config, '"targetStepIdx":2', '"targetStepIdx":3')
WHERE type = 'receive'
  AND name = 'ReceiveSlotMapWFH'
  AND config LIKE '%"targetStepIdx":2%';

UPDATE flow_step
SET config = replace(config, '"targetStepIdx":4', '"targetStepIdx":5')
WHERE type = 'receive'
  AND name = 'SlotMapVerifyOK'
  AND config LIKE '%"targetStepIdx":4%';

UPDATE flow_step
SET config = replace(config, '"targetStepIdx":6', '"targetStepIdx":7')
WHERE type = 'receive'
  AND name = 'PJ_IN_Quque'
  AND config LIKE '%"targetStepIdx":6%';

UPDATE flow_step
SET config = replace(config, '"targetStepIdx":2', '"targetStepIdx":3')
WHERE type = 'receive'
  AND name = 'ProcessCarrier'
  AND config LIKE '%"targetStepIdx":2%';

UPDATE flow_step
SET config = replace(config, '"targetStepIdx":5', '"targetStepIdx":6')
WHERE type = 'receive'
  AND name = 'ProcessCarrierSlotmap'
  AND config LIKE '%"targetStepIdx":5%';

UPDATE flow_template
SET steps = replace(steps, '\"targetStepIdx\":0', '\"targetStepIdx\":__FIX_RULE_1__')
WHERE name IN ('FixBuffer_EQP Template', 'FixBuffer_Host Template')
  AND steps LIKE '%\"targetStepIdx\":0%';

UPDATE flow_template
SET steps = replace(steps, '\"targetStepIdx\":2', '\"targetStepIdx\":__FIX_RULE_3__')
WHERE name IN ('FixBuffer_EQP Template', 'FixBuffer_Host Template')
  AND steps LIKE '%\"targetStepIdx\":2%';

UPDATE flow_template
SET steps = replace(steps, '\"targetStepIdx\":4', '\"targetStepIdx\":__FIX_RULE_5__')
WHERE name IN ('FixBuffer_EQP Template', 'FixBuffer_Host Template')
  AND steps LIKE '%\"targetStepIdx\":4%';

UPDATE flow_template
SET steps = replace(steps, '\"targetStepIdx\":5', '\"targetStepIdx\":__FIX_RULE_6__')
WHERE name IN ('FixBuffer_EQP Template', 'FixBuffer_Host Template')
  AND steps LIKE '%\"targetStepIdx\":5%';

UPDATE flow_template
SET steps = replace(steps, '\"targetStepIdx\":6', '\"targetStepIdx\":__FIX_RULE_7__')
WHERE name IN ('FixBuffer_EQP Template', 'FixBuffer_Host Template')
  AND steps LIKE '%\"targetStepIdx\":6%';

UPDATE flow_template
SET steps = replace(
  replace(
    replace(
      replace(
        replace(steps,
          '__FIX_RULE_1__', '1'),
        '__FIX_RULE_3__', '3'),
      '__FIX_RULE_5__', '5'),
    '__FIX_RULE_6__', '6'),
  '__FIX_RULE_7__', '7')
WHERE name IN ('FixBuffer_EQP Template', 'FixBuffer_Host Template')
  AND steps LIKE '%__FIX_RULE_%';
