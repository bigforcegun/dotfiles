    .syntax unified
    .cpu cortex-m0
    .thumb
    .equ rgb_disable,    0x08009160
    .equ rgb_enable,     0x08009124
    .equ rgb_is_enabled, 0x08009180
    .equ rgb_set_color,  0x08007bf0
    .equ rgb_flush,      0x08007be0
    .equ raw_hid_send,   0x0800b794
    .equ watchdog_on,    0x08003090
    .equ busy_flag,      0x2000108b
    .equ LED_COUNT, 105
    .text
    .thumb_func
    .global led_command
led_command:
    push {r3, r4, r5, r6, r7, lr}
    movs r4, r0
    movs r5, r1
    ldrb r0, [r4]
    subs r0, #0x24
    cmp  r0, #3
    bhi  not_ours
    beq  cmd_count
    cmp  r0, #1
    beq  cmd_on
    bhi  cmd_off
cmd_data:
    bl   rgb_is_enabled
    cmp  r0, #0
    bne  done
    ldrb r5, [r4, #1]
    ldrb r7, [r4, #2]
    lsls r6, r7, #25
    lsrs r6, r6, #25
    cmp  r6, #9
    bls  1f
    movs r6, #9
1:  adds r4, #3
2:  cmp  r6, #0
    beq  3f
    movs r0, r5
    ldrb r1, [r4]
    ldrb r2, [r4, #1]
    ldrb r3, [r4, #2]
    bl   rgb_set_color
    adds r4, #3
    adds r5, #1
    subs r6, #1
    b    2b
3:  lsls r7, r7, #24
    bmi  done
    bl   rgb_flush
    b    done
cmd_on:
    bl   rgb_disable
    movs r0, #1
    b    reply
cmd_off:
    bl   rgb_enable
    movs r0, #1
    b    reply
cmd_count:
    movs r0, #LED_COUNT
reply:
    strb r0, [r4, #1]
    bl   finish
    movs r0, r4
    movs r1, r5
    bl   raw_hid_send
    b    handled
done:
    bl   finish
handled:
    movs r0, #1
    pop  {r3, r4, r5, r6, r7, pc}
not_ours:
    movs r0, #0
    pop  {r3, r4, r5, r6, r7, pc}
finish:
    push {r3, lr}
    bl   watchdog_on
    movs r2, #0
    ldr  r3, =busy_flag
    strb r2, [r3]
    pop  {r3, pc}
    .align 2
    .ltorg
