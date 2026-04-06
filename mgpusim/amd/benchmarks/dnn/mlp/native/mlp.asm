	.text
	.hsa_code_object_version 2,1
	.hsa_code_object_isa 8,0,3,"AMD","AMDGPU"
	.protected	fused_mlp       ; -- Begin function fused_mlp
	.globl	fused_mlp
	.p2align	8
	.type	fused_mlp,@function
	.amdgpu_hsa_kernel fused_mlp
fused_mlp:                              ; @fused_mlp
fused_mlp$local:
	.amd_kernel_code_t
		amd_code_version_major = 1
		amd_code_version_minor = 2
		amd_machine_kind = 1
		amd_machine_version_major = 8
		amd_machine_version_minor = 0
		amd_machine_version_stepping = 3
		kernel_code_entry_byte_offset = 256
		kernel_code_prefetch_byte_size = 0
		granulated_workitem_vgpr_count = 3
		granulated_wavefront_sgpr_count = 11
		priority = 0
		float_mode = 192
		priv = 0
		enable_dx10_clamp = 1
		debug_mode = 0
		enable_ieee_mode = 1
		enable_wgp_mode = 0
		enable_mem_ordered = 0
		enable_fwd_progress = 0
		enable_sgpr_private_segment_wave_byte_offset = 0
		user_sgpr_count = 8
		enable_trap_handler = 0
		enable_sgpr_workgroup_id_x = 1
		enable_sgpr_workgroup_id_y = 1
		enable_sgpr_workgroup_id_z = 0
		enable_sgpr_workgroup_info = 0
		enable_vgpr_workitem_id = 1
		enable_exception_msb = 0
		granulated_lds_size = 0
		enable_exception = 0
		enable_sgpr_private_segment_buffer = 1
		enable_sgpr_dispatch_ptr = 1
		enable_sgpr_queue_ptr = 0
		enable_sgpr_kernarg_segment_ptr = 1
		enable_sgpr_dispatch_id = 0
		enable_sgpr_flat_scratch_init = 0
		enable_sgpr_private_segment_size = 0
		enable_sgpr_grid_workgroup_count_x = 0
		enable_sgpr_grid_workgroup_count_y = 0
		enable_sgpr_grid_workgroup_count_z = 0
		enable_wavefront_size32 = 0
		enable_ordered_append_gds = 0
		private_element_size = 1
		is_ptr64 = 1
		is_dynamic_callstack = 0
		is_debug_enabled = 0
		is_xnack_enabled = 0
		workitem_private_segment_byte_size = 0
		workgroup_group_segment_byte_size = 1024
		gds_segment_byte_size = 0
		kernarg_segment_byte_size = 136
		workgroup_fbarrier_count = 0
		wavefront_sgpr_count = 96
		workitem_vgpr_count = 13
		reserved_vgpr_first = 0
		reserved_vgpr_count = 0
		reserved_sgpr_first = 0
		reserved_sgpr_count = 0
		debug_wavefront_private_segment_offset_sgpr = 0
		debug_private_segment_buffer_sgpr = 0
		kernarg_segment_alignment = 4
		group_segment_alignment = 4
		private_segment_alignment = 4
		wavefront_size = 6
		call_convention = -1
		runtime_loader_kernel_symbol = 0
	.end_amd_kernel_code_t
; %bb.0:
	s_load_dwordx8 s[12:19], s[6:7], 0x0
	s_load_dword s4, s[4:5], 0x4
	v_mov_b32_e32 v4, 0
	s_waitcnt lgkmcnt(0)
	s_lshr_b32 s0, s4, 16
	s_mul_i32 s9, s9, s0
	s_load_dwordx4 s[20:23], s[6:7], 0x40
	s_load_dwordx4 s[0:3], s[6:7], 0x50
	s_waitcnt lgkmcnt(0)
	s_add_i32 s1, s2, s9
	v_add_u32_e32 v2, vcc, s1, v1
	s_and_b32 s1, s4, 0xffff
	s_mul_i32 s8, s8, s1
	s_add_i32 s0, s0, s8
	v_add_u32_e32 v0, vcc, s0, v0
	s_cmp_lt_i32 s14, 1
	v_cmp_gt_i32_e64 s[0:1], s12, v2
	s_cbranch_scc1 BB0_137
; %bb.1:
	s_add_i32 s2, s14, 15
	s_load_dwordx8 s[4:11], s[6:7], 0x20
	s_ashr_i32 s3, s2, 31
	s_lshr_b32 s3, s3, 28
	s_add_i32 s2, s2, s3
	s_ashr_i32 s27, s14, 31
	s_mov_b32 s26, s14
	s_ashr_i32 s12, s2, 4
	s_lshl_b64 s[26:27], s[26:27], 2
	s_waitcnt lgkmcnt(0)
	s_add_u32 s28, s6, 4
	s_addc_u32 s29, s7, 0
	s_add_u32 s30, s6, 8
	s_addc_u32 s31, s7, 0
	s_add_u32 s33, s6, 12
	s_addc_u32 s34, s7, 0
	s_add_u32 s35, s6, 16
	s_addc_u32 s36, s7, 0
	s_add_u32 s37, s6, 20
	s_addc_u32 s38, s7, 0
	s_add_u32 s39, s6, 24
	s_addc_u32 s40, s7, 0
	s_add_u32 s41, s6, 28
	s_addc_u32 s42, s7, 0
	s_add_u32 s43, s6, 32
	s_addc_u32 s44, s7, 0
	s_add_u32 s45, s6, 36
	s_addc_u32 s46, s7, 0
	s_add_u32 s47, s6, 40
	s_addc_u32 s48, s7, 0
	s_add_u32 s49, s6, 44
	s_addc_u32 s50, s7, 0
	v_mul_lo_u32 v4, s13, v2
	s_add_u32 s51, s6, 48
	s_addc_u32 s52, s7, 0
	s_add_u32 s53, s6, 52
	v_ashrrev_i32_e32 v5, 31, v4
	s_addc_u32 s54, s7, 0
	v_lshlrev_b64 v[5:6], 2, v[4:5]
	s_add_u32 s55, s6, 56
	v_mul_lo_u32 v3, v2, s14
	s_addc_u32 s56, s7, 0
	s_add_u32 s57, s6, 60
	v_mov_b32_e32 v4, s5
	v_add_u32_e32 v5, vcc, s4, v5
	v_addc_u32_e32 v6, vcc, v4, v6, vcc
	v_cmp_lt_i32_e64 s[24:25], s13, 1
	v_cmp_gt_i32_e64 s[2:3], s15, v0
	v_lshlrev_b32_e32 v1, 6, v1
	s_addc_u32 s58, s7, 0
	s_mov_b32 s60, 0
	v_mov_b32_e32 v4, 0
	s_mov_b32 s59, 0
	s_branch BB0_3
BB0_2:                                  ; %Flow391
                                        ;   in Loop: Header=BB0_3 Depth=1
	s_or_b64 exec, exec, s[4:5]
	s_add_i32 s59, s59, 1
	s_add_i32 s60, s60, 16
	s_cmp_ge_i32 s59, s12
	s_waitcnt lgkmcnt(0)
	s_barrier
	s_waitcnt lgkmcnt(0)
	s_cbranch_scc1 BB0_137
BB0_3:                                  ; =>This Loop Header: Depth=1
                                        ;     Child Loop BB0_41 Depth 2
                                        ;     Child Loop BB0_45 Depth 2
                                        ;     Child Loop BB0_49 Depth 2
                                        ;     Child Loop BB0_53 Depth 2
                                        ;     Child Loop BB0_57 Depth 2
                                        ;     Child Loop BB0_61 Depth 2
                                        ;     Child Loop BB0_65 Depth 2
                                        ;     Child Loop BB0_69 Depth 2
                                        ;     Child Loop BB0_73 Depth 2
                                        ;     Child Loop BB0_77 Depth 2
                                        ;     Child Loop BB0_81 Depth 2
                                        ;     Child Loop BB0_85 Depth 2
                                        ;     Child Loop BB0_89 Depth 2
                                        ;     Child Loop BB0_93 Depth 2
                                        ;     Child Loop BB0_97 Depth 2
                                        ;     Child Loop BB0_101 Depth 2
	s_mov_b32 m0, -1
	s_and_saveexec_b64 s[62:63], s[0:1]
	s_cbranch_execz BB0_104
; %bb.4:                                ;   in Loop: Header=BB0_3 Depth=1
	s_lshl_b32 s64, s59, 4
	v_mov_b32_e32 v7, s14
	v_cmp_lt_i32_e64 s[4:5], s64, v7
	s_andn2_b64 vcc, exec, s[24:25]
	s_mov_b32 m0, -1
	s_cbranch_vccnz BB0_38
; %bb.5:                                ;   in Loop: Header=BB0_3 Depth=1
	s_and_b64 vcc, exec, s[4:5]
	v_mov_b32_e32 v7, 0
	s_cbranch_vccz BB0_7
; %bb.6:                                ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s64, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_7:                                  ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 1
	ds_write_b32 v1, v7
	s_cmp_lt_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc0 BB0_9
; %bb.8:                                ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_9:                                  ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 2
	ds_write_b32 v1, v7 offset:4
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_11
; %bb.10:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_11:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 3
	ds_write_b32 v1, v7 offset:8
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_13
; %bb.12:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_13:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 4
	ds_write_b32 v1, v7 offset:12
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_15
; %bb.14:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_15:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 5
	ds_write_b32 v1, v7 offset:16
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_17
; %bb.16:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_17:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 6
	ds_write_b32 v1, v7 offset:20
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_19
; %bb.18:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_19:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 7
	ds_write_b32 v1, v7 offset:24
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_21
; %bb.20:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_21:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 8
	ds_write_b32 v1, v7 offset:28
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_23
; %bb.22:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_23:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 9
	ds_write_b32 v1, v7 offset:32
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_25
; %bb.24:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_25:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 10
	ds_write_b32 v1, v7 offset:36
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_27
; %bb.26:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_27:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 11
	ds_write_b32 v1, v7 offset:40
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_29
; %bb.28:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_29:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 12
	ds_write_b32 v1, v7 offset:44
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_31
; %bb.30:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_31:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 13
	ds_write_b32 v1, v7 offset:48
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_33
; %bb.32:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_33:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 14
	ds_write_b32 v1, v7 offset:52
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v7, 0
	s_cbranch_scc1 BB0_35
; %bb.34:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e64 v7, s16, 0
BB0_35:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 15
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	ds_write_b32 v1, v7 offset:56
	s_cbranch_scc1 BB0_37
; %bb.36:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s61, v3
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s9
	v_add_u32_e32 v7, vcc, s8, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v7
	v_mac_f32_e64 v8, s16, 0
BB0_37:                                 ; %Flow392
                                        ;   in Loop: Header=BB0_3 Depth=1
	s_mov_b64 s[66:67], 0
	s_and_b64 vcc, exec, s[66:67]
	s_cbranch_vccnz BB0_39
	s_branch BB0_103
BB0_38:                                 ;   in Loop: Header=BB0_3 Depth=1
                                        ; implicit-def: $vgpr8
	s_cbranch_execz BB0_103
BB0_39:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_ashr_i32 s61, s60, 31
	s_andn2_b64 vcc, exec, s[4:5]
	v_mov_b32_e32 v7, 0
	s_cbranch_vccnz BB0_43
; %bb.40:                               ; %.preheader51.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	s_lshl_b64 s[4:5], s[60:61], 2
	s_add_u32 s4, s6, s4
	v_mov_b32_e32 v10, v6
	s_addc_u32 s5, s7, s5
	v_mov_b32_e32 v8, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v9, v5
BB0_41:                                 ; %.preheader51
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v12, s5
	v_mov_b32_e32 v11, s4
	flat_load_dword v7, v[9:10]
	flat_load_dword v11, v[11:12]
	s_add_u32 s4, s4, s26
	v_add_u32_e32 v9, vcc, 4, v9
	s_addc_u32 s5, s5, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v10, vcc, 0, v10, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v8, v7, v11
	s_cbranch_scc1 BB0_41
; %bb.42:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v9, vcc, s64, v3
	v_ashrrev_i32_e32 v10, 31, v9
	v_lshlrev_b64 v[9:10], 2, v[9:10]
	v_mov_b32_e32 v7, s9
	v_add_u32_e32 v9, vcc, s8, v9
	v_addc_u32_e32 v10, vcc, v7, v10, vcc
	flat_load_dword v7, v[9:10]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v7, s17, v7
	v_mac_f32_e32 v7, s16, v8
BB0_43:                                 ; %Flow408
                                        ;   in Loop: Header=BB0_3 Depth=1
	s_lshl_b64 s[92:93], s[60:61], 2
	s_add_u32 s4, s57, s92
	s_addc_u32 s5, s58, s93
	s_add_u32 s66, s55, s92
	s_addc_u32 s67, s56, s93
	s_add_u32 s68, s53, s92
	s_addc_u32 s69, s54, s93
	s_add_u32 s70, s51, s92
	s_addc_u32 s71, s52, s93
	s_add_u32 s72, s49, s92
	s_addc_u32 s73, s50, s93
	s_add_u32 s74, s47, s92
	s_addc_u32 s75, s48, s93
	s_add_u32 s76, s45, s92
	s_addc_u32 s77, s46, s93
	s_add_u32 s78, s43, s92
	s_addc_u32 s79, s44, s93
	s_add_u32 s80, s41, s92
	s_addc_u32 s81, s42, s93
	s_add_u32 s82, s39, s92
	s_addc_u32 s83, s40, s93
	s_add_u32 s84, s37, s92
	s_addc_u32 s85, s38, s93
	s_add_u32 s86, s35, s92
	s_addc_u32 s87, s36, s93
	s_add_u32 s88, s33, s92
	s_addc_u32 s89, s34, s93
	s_add_u32 s90, s30, s92
	s_addc_u32 s91, s31, s93
	s_add_u32 s92, s28, s92
	s_addc_u32 s93, s29, s93
	s_or_b32 s61, s64, 1
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	ds_write_b32 v1, v7
	s_cbranch_scc1 BB0_47
; %bb.44:                               ; %.preheader50.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_45:                                 ; %.preheader50
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s92
	v_mov_b32_e32 v11, s93
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s92, s92, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s93, s93, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_45
; %bb.46:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_47:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 2
	ds_write_b32 v1, v8 offset:4
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_51
; %bb.48:                               ; %.preheader49.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_49:                                 ; %.preheader49
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s90
	v_mov_b32_e32 v11, s91
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s90, s90, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s91, s91, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_49
; %bb.50:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_51:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 3
	ds_write_b32 v1, v8 offset:8
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_55
; %bb.52:                               ; %.preheader48.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_53:                                 ; %.preheader48
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s88
	v_mov_b32_e32 v11, s89
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s88, s88, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s89, s89, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_53
; %bb.54:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_55:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 4
	ds_write_b32 v1, v8 offset:12
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_59
; %bb.56:                               ; %.preheader47.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_57:                                 ; %.preheader47
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s86
	v_mov_b32_e32 v11, s87
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s86, s86, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s87, s87, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_57
; %bb.58:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_59:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 5
	ds_write_b32 v1, v8 offset:16
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_63
; %bb.60:                               ; %.preheader46.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_61:                                 ; %.preheader46
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s84
	v_mov_b32_e32 v11, s85
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s84, s84, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s85, s85, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_61
; %bb.62:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_63:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 6
	ds_write_b32 v1, v8 offset:20
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_67
; %bb.64:                               ; %.preheader45.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_65:                                 ; %.preheader45
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s82
	v_mov_b32_e32 v11, s83
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s82, s82, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s83, s83, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_65
; %bb.66:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_67:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 7
	ds_write_b32 v1, v8 offset:24
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_71
; %bb.68:                               ; %.preheader44.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_69:                                 ; %.preheader44
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s80
	v_mov_b32_e32 v11, s81
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s80, s80, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s81, s81, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_69
; %bb.70:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_71:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 8
	ds_write_b32 v1, v8 offset:28
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_75
; %bb.72:                               ; %.preheader43.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_73:                                 ; %.preheader43
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s78
	v_mov_b32_e32 v11, s79
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s78, s78, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s79, s79, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_73
; %bb.74:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_75:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 9
	ds_write_b32 v1, v8 offset:32
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_79
; %bb.76:                               ; %.preheader42.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_77:                                 ; %.preheader42
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s76
	v_mov_b32_e32 v11, s77
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s76, s76, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s77, s77, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_77
; %bb.78:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_79:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 10
	ds_write_b32 v1, v8 offset:36
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_83
; %bb.80:                               ; %.preheader41.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_81:                                 ; %.preheader41
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s74
	v_mov_b32_e32 v11, s75
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s74, s74, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s75, s75, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_81
; %bb.82:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_83:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 11
	ds_write_b32 v1, v8 offset:40
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_87
; %bb.84:                               ; %.preheader40.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_85:                                 ; %.preheader40
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s72
	v_mov_b32_e32 v11, s73
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s72, s72, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s73, s73, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_85
; %bb.86:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_87:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 12
	ds_write_b32 v1, v8 offset:44
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_91
; %bb.88:                               ; %.preheader39.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_89:                                 ; %.preheader39
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s70
	v_mov_b32_e32 v11, s71
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s70, s70, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s71, s71, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_89
; %bb.90:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_91:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 13
	ds_write_b32 v1, v8 offset:48
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_95
; %bb.92:                               ; %.preheader38.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_93:                                 ; %.preheader38
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s68
	v_mov_b32_e32 v11, s69
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s68, s68, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s69, s69, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_93
; %bb.94:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_95:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 14
	ds_write_b32 v1, v8 offset:52
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_99
; %bb.96:                               ; %.preheader37.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s65, s13
	v_mov_b32_e32 v8, v5
BB0_97:                                 ; %.preheader37
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v10, s66
	v_mov_b32_e32 v11, s67
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s66, s66, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s67, s67, s27
	s_add_i32 s65, s65, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s65, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_97
; %bb.98:                               ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_99:                                 ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s64, 15
	ds_write_b32 v1, v8 offset:56
	s_cmp_ge_i32 s61, s14
	v_mov_b32_e32 v8, 0
	s_cbranch_scc1 BB0_103
; %bb.100:                              ; %.preheader.preheader
                                        ;   in Loop: Header=BB0_3 Depth=1
	v_mov_b32_e32 v9, v6
	v_mov_b32_e32 v7, 0
	s_mov_b32 s64, s13
	v_mov_b32_e32 v8, v5
BB0_101:                                ; %.preheader
                                        ;   Parent Loop BB0_3 Depth=1
                                        ; =>  This Inner Loop Header: Depth=2
	v_mov_b32_e32 v11, s5
	v_mov_b32_e32 v10, s4
	flat_load_dword v12, v[8:9]
	flat_load_dword v10, v[10:11]
	s_add_u32 s4, s4, s26
	v_add_u32_e32 v8, vcc, 4, v8
	s_addc_u32 s5, s5, s27
	s_add_i32 s64, s64, -1
	v_addc_u32_e32 v9, vcc, 0, v9, vcc
	s_cmp_lg_u32 s64, 0
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v7, v12, v10
	s_cbranch_scc1 BB0_101
; %bb.102:                              ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v8, vcc, s61, v3
	v_ashrrev_i32_e32 v9, 31, v8
	v_lshlrev_b64 v[8:9], 2, v[8:9]
	v_mov_b32_e32 v10, s9
	v_add_u32_e32 v8, vcc, s8, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v8, s17, v8
	v_mac_f32_e32 v8, s16, v7
BB0_103:                                ; %Flow410
                                        ;   in Loop: Header=BB0_3 Depth=1
	ds_write_b32 v1, v8 offset:60
BB0_104:                                ; %Flow411
                                        ;   in Loop: Header=BB0_3 Depth=1
	s_or_b64 exec, exec, s[62:63]
	s_waitcnt lgkmcnt(0)
	s_barrier
	s_waitcnt lgkmcnt(0)
	s_and_saveexec_b64 s[4:5], s[2:3]
	s_cbranch_execz BB0_2
; %bb.105:                              ;   in Loop: Header=BB0_3 Depth=1
	s_lshl_b32 s61, s59, 4
	s_mul_i32 s62, s61, s15
	s_cmp_ge_i32 s61, s14
	v_add_u32_e32 v7, vcc, s62, v0
	s_cbranch_scc1 BB0_107
; %bb.106:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_107:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 1
	s_cmp_lt_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_mov_b32 m0, -1
	s_cbranch_scc0 BB0_109
; %bb.108:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:4
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_109:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 2
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_cbranch_scc1 BB0_111
; %bb.110:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:8
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_111:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 3
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_mov_b32 m0, -1
	s_cbranch_scc1 BB0_113
; %bb.112:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:12
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_113:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 4
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_cbranch_scc1 BB0_115
; %bb.114:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:16
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_115:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 5
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_mov_b32 m0, -1
	s_cbranch_scc1 BB0_117
; %bb.116:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:20
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_117:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 6
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_cbranch_scc1 BB0_119
; %bb.118:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:24
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_119:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 7
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_mov_b32 m0, -1
	s_cbranch_scc1 BB0_121
; %bb.120:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:28
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_121:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 8
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_cbranch_scc1 BB0_123
; %bb.122:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:32
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_123:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 9
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_mov_b32 m0, -1
	s_cbranch_scc1 BB0_125
; %bb.124:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:36
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_125:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 10
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_cbranch_scc1 BB0_127
; %bb.126:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:40
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_127:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 11
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_mov_b32 m0, -1
	s_cbranch_scc1 BB0_129
; %bb.128:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:44
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_129:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 12
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_cbranch_scc1 BB0_131
; %bb.130:                              ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:48
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
BB0_131:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 13
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_mov_b32 m0, -1
	s_cbranch_scc0 BB0_134
; %bb.132:                              ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s62, s61, 14
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_cbranch_scc0 BB0_135
BB0_133:                                ;   in Loop: Header=BB0_3 Depth=1
	s_or_b32 s61, s61, 15
	s_cmp_ge_i32 s61, s14
	s_cbranch_scc1 BB0_2
	s_branch BB0_136
BB0_134:                                ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:52
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
	s_or_b32 s62, s61, 14
	s_cmp_ge_i32 s62, s14
	v_add_u32_e32 v7, vcc, s15, v7
	s_cbranch_scc1 BB0_133
BB0_135:                                ;   in Loop: Header=BB0_3 Depth=1
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[8:9], 2, v[7:8]
	v_mov_b32_e32 v10, s11
	v_add_u32_e32 v8, vcc, s10, v8
	v_addc_u32_e32 v9, vcc, v10, v9, vcc
	flat_load_dword v8, v[8:9]
	ds_read_b32 v10, v1 offset:56
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v10, v8
	s_or_b32 s61, s61, 15
	s_cmp_ge_i32 s61, s14
	s_cbranch_scc1 BB0_2
BB0_136:                                ;   in Loop: Header=BB0_3 Depth=1
	v_add_u32_e32 v7, vcc, s15, v7
	v_ashrrev_i32_e32 v8, 31, v7
	v_lshlrev_b64 v[7:8], 2, v[7:8]
	v_mov_b32_e32 v9, s11
	v_add_u32_e32 v7, vcc, s10, v7
	v_addc_u32_e32 v8, vcc, v9, v8, vcc
	flat_load_dword v7, v[7:8]
	s_mov_b32 m0, -1
	ds_read_b32 v9, v1 offset:60
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mac_f32_e32 v4, v9, v7
	s_branch BB0_2
BB0_137:                                ; %Flow413
	v_cmp_gt_i32_e32 vcc, s15, v0
	s_and_b64 s[0:1], s[0:1], vcc
	s_and_saveexec_b64 s[2:3], s[0:1]
	s_cbranch_execz BB0_139
; %bb.138:
	v_mul_lo_u32 v1, v2, s15
	v_mov_b32_e32 v3, s21
	v_mov_b32_e32 v5, s23
	v_add_u32_e32 v0, vcc, v0, v1
	v_ashrrev_i32_e32 v1, 31, v0
	v_lshlrev_b64 v[0:1], 2, v[0:1]
	v_add_u32_e32 v2, vcc, s20, v0
	v_addc_u32_e32 v3, vcc, v3, v1, vcc
	flat_load_dword v2, v[2:3]
	v_add_u32_e32 v0, vcc, s22, v0
	v_addc_u32_e32 v1, vcc, v5, v1, vcc
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v2, s19, v2
	v_mac_f32_e32 v2, s18, v4
	flat_store_dword v[0:1], v2
BB0_139:
	s_endpgm
.Lfunc_end0:
	.size	fused_mlp, .Lfunc_end0-fused_mlp
                                        ; -- End function
	.section	.AMDGPU.csdata
; Kernel info:
; codeLenInByte = 5352
; NumSgprs: 96
; NumVgprs: 13
; ScratchSize: 0
; MemoryBound: 0
; FloatMode: 192
; IeeeMode: 1
; LDSByteSize: 1024 bytes/workgroup (compile time only)
; SGPRBlocks: 11
; VGPRBlocks: 3
; NumSGPRsForWavesPerEU: 96
; NumVGPRsForWavesPerEU: 13
; Occupancy: 8
; WaveLimiterHint : 1
; COMPUTE_PGM_RSRC2:USER_SGPR: 8
; COMPUTE_PGM_RSRC2:TRAP_HANDLER: 0
; COMPUTE_PGM_RSRC2:TGID_X_EN: 1
; COMPUTE_PGM_RSRC2:TGID_Y_EN: 1
; COMPUTE_PGM_RSRC2:TGID_Z_EN: 0
; COMPUTE_PGM_RSRC2:TIDIG_COMP_CNT: 1
	.ident	"clang version 11.0.0 (/src/external/llvm-project/clang b98349b12ffa706d0e863a3f1176b20d2a6c438b)"
	.section	".note.GNU-stack"
	.addrsig
	.amd_amdgpu_isa "amdgcn-amd-amdhsa--gfx803"
	.amd_amdgpu_hsa_metadata
---
Version:         [ 1, 0 ]
Kernels:
  - Name:            fused_mlp
    SymbolName:      'fused_mlp@kd'
    Language:        OpenCL C
    LanguageVersion: [ 1, 2 ]
    Args:
      - Name:            m
        TypeName:        int
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       I32
        AccQual:         Default
      - Name:            k1
        TypeName:        int
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       I32
        AccQual:         Default
      - Name:            n1
        TypeName:        int
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       I32
        AccQual:         Default
      - Name:            n2
        TypeName:        int
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       I32
        AccQual:         Default
      - Name:            alpha1
        TypeName:        float
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       F32
        AccQual:         Default
      - Name:            beta1
        TypeName:        float
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       F32
        AccQual:         Default
      - Name:            alpha2
        TypeName:        float
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       F32
        AccQual:         Default
      - Name:            beta2
        TypeName:        float
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       F32
        AccQual:         Default
      - Name:            A
        TypeName:        'float*'
        Size:            8
        Align:           8
        ValueKind:       GlobalBuffer
        ValueType:       F32
        AddrSpaceQual:   Global
        AccQual:         Default
        IsConst:         true
      - Name:            W1
        TypeName:        'float*'
        Size:            8
        Align:           8
        ValueKind:       GlobalBuffer
        ValueType:       F32
        AddrSpaceQual:   Global
        AccQual:         Default
        IsConst:         true
      - Name:            bias1
        TypeName:        'float*'
        Size:            8
        Align:           8
        ValueKind:       GlobalBuffer
        ValueType:       F32
        AddrSpaceQual:   Global
        AccQual:         Default
        IsConst:         true
      - Name:            W2
        TypeName:        'float*'
        Size:            8
        Align:           8
        ValueKind:       GlobalBuffer
        ValueType:       F32
        AddrSpaceQual:   Global
        AccQual:         Default
        IsConst:         true
      - Name:            bias2
        TypeName:        'float*'
        Size:            8
        Align:           8
        ValueKind:       GlobalBuffer
        ValueType:       F32
        AddrSpaceQual:   Global
        AccQual:         Default
        IsConst:         true
      - Name:            D
        TypeName:        'float*'
        Size:            8
        Align:           8
        ValueKind:       GlobalBuffer
        ValueType:       F32
        AddrSpaceQual:   Global
        AccQual:         Default
      - Size:            8
        Align:           8
        ValueKind:       HiddenGlobalOffsetX
        ValueType:       I64
      - Size:            8
        Align:           8
        ValueKind:       HiddenGlobalOffsetY
        ValueType:       I64
      - Size:            8
        Align:           8
        ValueKind:       HiddenGlobalOffsetZ
        ValueType:       I64
      - Size:            8
        Align:           8
        ValueKind:       HiddenNone
        ValueType:       I8
        AddrSpaceQual:   Global
      - Size:            8
        Align:           8
        ValueKind:       HiddenNone
        ValueType:       I8
        AddrSpaceQual:   Global
      - Size:            8
        Align:           8
        ValueKind:       HiddenNone
        ValueType:       I8
        AddrSpaceQual:   Global
      - Size:            8
        Align:           8
        ValueKind:       HiddenMultiGridSyncArg
        ValueType:       I8
        AddrSpaceQual:   Global
    CodeProps:
      KernargSegmentSize: 136
      GroupSegmentFixedSize: 1024
      PrivateSegmentFixedSize: 0
      KernargSegmentAlign: 8
      WavefrontSize:   64
      NumSGPRs:        96
      NumVGPRs:        13
      MaxFlatWorkGroupSize: 256
...

	.end_amd_amdgpu_hsa_metadata
