	.text
	.hsa_code_object_version 2,1
	.hsa_code_object_isa 7,0,0,"AMD","AMDGPU"
	.protected	gemm            ; -- Begin function gemm
	.globl	gemm
	.p2align	8
	.type	gemm,@function
	.amdgpu_hsa_kernel gemm
gemm:                                   ; @gemm
gemm$local:
	.amd_kernel_code_t
		amd_code_version_major = 1
		amd_code_version_minor = 2
		amd_machine_kind = 1
		amd_machine_version_major = 7
		amd_machine_version_minor = 0
		amd_machine_version_stepping = 0
		kernel_code_entry_byte_offset = 256
		kernel_code_prefetch_byte_size = 0
		granulated_workitem_vgpr_count = 4
		granulated_wavefront_sgpr_count = 3
		priority = 0
		float_mode = 240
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
		is_xnack_enabled = 1
		workitem_private_segment_byte_size = 0
		workgroup_group_segment_byte_size = 2048
		gds_segment_byte_size = 0
		kernarg_segment_byte_size = 112
		workgroup_fbarrier_count = 0
		wavefront_sgpr_count = 26
		workitem_vgpr_count = 18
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
	s_load_dwordx2 s[0:1], s[6:7], 0xe
	s_load_dword s2, s[4:5], 0x1
	v_mov_b32_e32 v2, 0
	s_waitcnt lgkmcnt(0)
	s_and_b32 s3, s2, 0xffff
	v_mov_b32_e32 v3, s1
	s_mul_i32 s8, s8, s3
	s_add_u32 s10, s6, 56
	v_add_i32_e32 v4, vcc, s8, v0
	v_add_i32_e32 v4, vcc, s0, v4
	v_addc_u32_e32 v5, vcc, 0, v3, vcc
	s_addc_u32 s11, s7, 0
	v_mov_b32_e32 v3, v5
	v_cmp_ne_u64_e32 vcc, 0, v[2:3]
                                        ; implicit-def: $vgpr2_vgpr3
	s_and_saveexec_b64 s[0:1], vcc
	s_xor_b64 s[4:5], exec, s[0:1]
	s_cbranch_execz BB0_2
; %bb.1:
	v_cvt_f32_u32_e32 v2, s3
	v_mov_b32_e32 v3, 0x4f800000
	s_mov_b32 s0, 0xcf800000
	s_sub_u32 s8, 0, s3
	v_mov_b32_e32 v6, 0
	v_mov_b32_e32 v7, 0
	v_fma_f32 v2, 0, v3, v2
	s_subb_u32 s12, 0, 0
	v_rcp_f32_e32 v2, v2
	v_mul_f32_e32 v2, 0x5f7ffffc, v2
	v_mul_f32_e32 v3, 0x2f800000, v2
	v_trunc_f32_e32 v3, v3
	v_fma_f32 v2, v3, s0, v2
	v_cvt_u32_f32_e32 v3, v3
	v_cvt_u32_f32_e32 v2, v2
	v_mul_lo_u32 v8, s8, v3
	v_mul_lo_u32 v9, s12, v2
	v_mul_hi_u32 v10, s8, v2
	v_mul_lo_u32 v11, s8, v2
	v_add_i32_e32 v8, vcc, v10, v8
	v_mul_hi_u32 v10, v2, v11
	v_mul_hi_u32 v12, v3, v11
	v_mul_lo_u32 v11, v3, v11
	v_add_i32_e32 v8, vcc, v8, v9
	v_mul_hi_u32 v9, v2, v8
	v_mul_lo_u32 v13, v2, v8
	v_mul_hi_u32 v14, v3, v8
	v_mul_lo_u32 v8, v3, v8
	v_add_i32_e32 v10, vcc, v10, v13
	v_addc_u32_e32 v9, vcc, v7, v9, vcc
	v_add_i32_e32 v10, vcc, v11, v10
	v_addc_u32_e32 v9, vcc, v9, v12, vcc
	v_addc_u32_e32 v10, vcc, v14, v6, vcc
	v_add_i32_e32 v8, vcc, v9, v8
	v_addc_u32_e32 v9, vcc, v7, v10, vcc
	v_add_i32_e64 v2, s[0:1], v2, v8
	v_addc_u32_e64 v8, vcc, v3, v9, s[0:1]
	v_mul_hi_u32 v10, s8, v2
	v_mul_lo_u32 v11, s12, v2
	v_mul_lo_u32 v12, s8, v2
	v_mul_lo_u32 v13, s8, v8
	v_mul_hi_u32 v14, v8, v12
	v_mul_lo_u32 v15, v8, v12
	v_mul_hi_u32 v12, v2, v12
	v_add_i32_e32 v10, vcc, v10, v13
	v_add_i32_e32 v10, vcc, v11, v10
	v_mul_hi_u32 v11, v8, v10
	v_mul_hi_u32 v13, v2, v10
	v_mul_lo_u32 v16, v2, v10
	v_mul_lo_u32 v8, v8, v10
	v_add_i32_e32 v10, vcc, v12, v16
	v_addc_u32_e32 v12, vcc, v7, v13, vcc
	v_add_i32_e32 v10, vcc, v15, v10
	v_addc_u32_e32 v10, vcc, v12, v14, vcc
	v_addc_u32_e32 v11, vcc, v11, v6, vcc
	v_add_i32_e32 v3, vcc, v3, v9
	v_add_i32_e32 v8, vcc, v10, v8
	v_addc_u32_e32 v9, vcc, v7, v11, vcc
	v_addc_u32_e64 v3, vcc, v3, v9, s[0:1]
	v_add_i32_e32 v2, vcc, v2, v8
	v_addc_u32_e32 v3, vcc, 0, v3, vcc
	v_mul_hi_u32 v8, v4, v2
	v_mul_hi_u32 v9, v5, v2
	v_mul_lo_u32 v2, v5, v2
	v_mul_hi_u32 v10, v4, v3
	v_mul_lo_u32 v11, v4, v3
	v_mul_hi_u32 v12, v5, v3
	v_mul_lo_u32 v3, v5, v3
	v_add_i32_e32 v8, vcc, v8, v11
	v_addc_u32_e32 v10, vcc, v7, v10, vcc
	v_add_i32_e32 v2, vcc, v8, v2
	v_addc_u32_e32 v2, vcc, v10, v9, vcc
	v_addc_u32_e32 v6, vcc, v12, v6, vcc
	v_add_i32_e32 v2, vcc, v2, v3
	v_addc_u32_e32 v3, vcc, v7, v6, vcc
	v_mul_hi_u32 v6, s3, v2
	v_mul_lo_u32 v7, s3, v2
	v_add_i32_e32 v8, vcc, 2, v2
	v_add_i32_e32 v9, vcc, 1, v2
	v_mul_lo_u32 v3, s3, v3
	v_add_i32_e32 v3, vcc, v6, v3
	v_sub_i32_e32 v6, vcc, v4, v7
	v_subb_u32_e32 v3, vcc, v5, v3, vcc
	v_cmp_le_u32_e32 vcc, s3, v6
	v_cndmask_b32_e64 v5, 0, -1, vcc
	v_subrev_i32_e32 v6, vcc, s3, v6
	v_subbrev_u32_e32 v7, vcc, 0, v3, vcc
	v_cmp_le_u32_e32 vcc, s3, v6
	v_cndmask_b32_e64 v6, 0, -1, vcc
	v_cmp_eq_u32_e32 vcc, 0, v3
	v_cndmask_b32_e32 v3, -1, v5, vcc
	v_cmp_eq_u32_e32 vcc, 0, v7
	v_cndmask_b32_e32 v5, -1, v6, vcc
	v_cmp_ne_u32_e32 vcc, 0, v5
	v_cndmask_b32_e32 v5, v9, v8, vcc
	v_cmp_ne_u32_e32 vcc, 0, v3
	v_cndmask_b32_e32 v2, v2, v5, vcc
BB0_2:                                  ; %Flow63
	s_or_saveexec_b64 s[4:5], s[4:5]
	s_load_dwordx4 s[12:15], s[6:7], 0x0
	s_load_dwordx8 s[16:23], s[6:7], 0x6
	s_xor_b64 exec, exec, s[4:5]
	s_cbranch_execz BB0_4
; %bb.3:
	v_cvt_f32_u32_e32 v2, s3
	v_rcp_iflag_f32_e32 v2, v2
	v_mul_f32_e32 v2, 0x4f800000, v2
	v_cvt_u32_f32_e32 v2, v2
	v_mul_hi_u32 v3, v2, s3
	v_mul_lo_u32 v5, v2, s3
	v_sub_i32_e32 v6, vcc, 0, v5
	v_cmp_eq_u32_e64 s[0:1], 0, v3
	v_cndmask_b32_e64 v3, v5, v6, s[0:1]
	v_mul_hi_u32 v3, v3, v2
	v_add_i32_e32 v5, vcc, v3, v2
	v_subrev_i32_e32 v2, vcc, v3, v2
	v_cndmask_b32_e64 v2, v2, v5, s[0:1]
	v_mul_hi_u32 v2, v2, v4
	v_mul_lo_u32 v3, v2, s3
	v_add_i32_e32 v5, vcc, 1, v2
	v_add_i32_e32 v6, vcc, -1, v2
	v_cmp_ge_u32_e32 vcc, v4, v3
	v_sub_i32_e64 v3, s[0:1], v4, v3
	v_cmp_le_u32_e64 s[0:1], s3, v3
	s_and_b64 s[0:1], s[0:1], vcc
	v_cndmask_b32_e64 v2, v2, v5, s[0:1]
	v_cndmask_b32_e32 v2, v6, v2, vcc
BB0_4:
	s_or_b64 exec, exec, s[4:5]
	s_load_dword s4, s[6:7], 0x4
	s_load_dwordx2 s[0:1], s[10:11], 0x2
	s_lshr_b32 s2, s2, 16
	v_mov_b32_e32 v4, 0
	s_mul_i32 s9, s9, s2
	v_add_i32_e32 v3, vcc, s9, v1
	s_waitcnt lgkmcnt(0)
	v_mov_b32_e32 v5, s1
	v_add_i32_e32 v3, vcc, s0, v3
	v_addc_u32_e32 v4, vcc, v5, v4, vcc
	v_mov_b32_e32 v5, 0
	v_mov_b32_e32 v6, v4
	v_cmp_ne_u64_e32 vcc, 0, v[5:6]
                                        ; implicit-def: $vgpr5_vgpr6
	s_and_saveexec_b64 s[0:1], vcc
	s_xor_b64 s[6:7], exec, s[0:1]
	s_cbranch_execz BB0_6
; %bb.5:
	v_cvt_f32_u32_e32 v5, s2
	v_mov_b32_e32 v6, 0x4f800000
	s_mov_b32 s0, 0xcf800000
	s_sub_u32 s3, 0, s2
	v_mov_b32_e32 v7, 0
	v_mov_b32_e32 v8, 0
	v_fma_f32 v5, 0, v6, v5
	s_subb_u32 s5, 0, 0
	v_rcp_f32_e32 v5, v5
	v_mul_f32_e32 v5, 0x5f7ffffc, v5
	v_mul_f32_e32 v6, 0x2f800000, v5
	v_trunc_f32_e32 v6, v6
	v_fma_f32 v5, v6, s0, v5
	v_cvt_u32_f32_e32 v6, v6
	v_cvt_u32_f32_e32 v5, v5
	v_mul_lo_u32 v9, s3, v6
	v_mul_lo_u32 v10, s5, v5
	v_mul_hi_u32 v11, s3, v5
	v_mul_lo_u32 v12, s3, v5
	v_add_i32_e32 v9, vcc, v11, v9
	v_mul_hi_u32 v11, v5, v12
	v_mul_hi_u32 v13, v6, v12
	v_mul_lo_u32 v12, v6, v12
	v_add_i32_e32 v9, vcc, v9, v10
	v_mul_hi_u32 v10, v5, v9
	v_mul_lo_u32 v14, v5, v9
	v_mul_hi_u32 v15, v6, v9
	v_mul_lo_u32 v9, v6, v9
	v_add_i32_e32 v11, vcc, v11, v14
	v_addc_u32_e32 v10, vcc, v8, v10, vcc
	v_add_i32_e32 v11, vcc, v12, v11
	v_addc_u32_e32 v10, vcc, v10, v13, vcc
	v_addc_u32_e32 v11, vcc, v15, v7, vcc
	v_add_i32_e32 v9, vcc, v10, v9
	v_addc_u32_e32 v10, vcc, v8, v11, vcc
	v_add_i32_e64 v5, s[0:1], v5, v9
	v_addc_u32_e64 v9, vcc, v6, v10, s[0:1]
	v_mul_hi_u32 v11, s3, v5
	v_mul_lo_u32 v12, s5, v5
	v_mul_lo_u32 v13, s3, v5
	v_mul_lo_u32 v14, s3, v9
	v_mul_hi_u32 v15, v9, v13
	v_mul_lo_u32 v16, v9, v13
	v_mul_hi_u32 v13, v5, v13
	v_add_i32_e32 v11, vcc, v11, v14
	v_add_i32_e32 v11, vcc, v12, v11
	v_mul_hi_u32 v12, v9, v11
	v_mul_hi_u32 v14, v5, v11
	v_mul_lo_u32 v17, v5, v11
	v_mul_lo_u32 v9, v9, v11
	v_add_i32_e32 v11, vcc, v13, v17
	v_addc_u32_e32 v13, vcc, v8, v14, vcc
	v_add_i32_e32 v11, vcc, v16, v11
	v_addc_u32_e32 v11, vcc, v13, v15, vcc
	v_addc_u32_e32 v12, vcc, v12, v7, vcc
	v_add_i32_e32 v6, vcc, v6, v10
	v_add_i32_e32 v9, vcc, v11, v9
	v_addc_u32_e32 v10, vcc, v8, v12, vcc
	v_addc_u32_e64 v6, vcc, v6, v10, s[0:1]
	v_add_i32_e32 v5, vcc, v5, v9
	v_addc_u32_e32 v6, vcc, 0, v6, vcc
	v_mul_hi_u32 v9, v3, v5
	v_mul_hi_u32 v10, v4, v5
	v_mul_lo_u32 v5, v4, v5
	v_mul_hi_u32 v11, v3, v6
	v_mul_lo_u32 v12, v3, v6
	v_mul_hi_u32 v13, v4, v6
	v_mul_lo_u32 v6, v4, v6
	v_add_i32_e32 v9, vcc, v9, v12
	v_addc_u32_e32 v11, vcc, v8, v11, vcc
	v_add_i32_e32 v5, vcc, v9, v5
	v_addc_u32_e32 v5, vcc, v11, v10, vcc
	v_addc_u32_e32 v7, vcc, v13, v7, vcc
	v_add_i32_e32 v5, vcc, v5, v6
	v_addc_u32_e32 v6, vcc, v8, v7, vcc
	v_mul_hi_u32 v7, s2, v5
	v_mul_lo_u32 v8, s2, v5
	v_add_i32_e32 v9, vcc, 2, v5
	v_add_i32_e32 v10, vcc, 1, v5
	v_mul_lo_u32 v6, s2, v6
	v_add_i32_e32 v6, vcc, v7, v6
	v_sub_i32_e32 v7, vcc, v3, v8
	v_subb_u32_e32 v4, vcc, v4, v6, vcc
	v_cmp_le_u32_e32 vcc, s2, v7
	v_cndmask_b32_e64 v6, 0, -1, vcc
	v_subrev_i32_e32 v7, vcc, s2, v7
	v_subbrev_u32_e32 v8, vcc, 0, v4, vcc
	v_cmp_le_u32_e32 vcc, s2, v7
	v_cndmask_b32_e64 v7, 0, -1, vcc
	v_cmp_eq_u32_e32 vcc, 0, v4
	v_cndmask_b32_e32 v4, -1, v6, vcc
	v_cmp_eq_u32_e32 vcc, 0, v8
	v_cndmask_b32_e32 v6, -1, v7, vcc
	v_cmp_ne_u32_e32 vcc, 0, v6
	v_cndmask_b32_e32 v6, v10, v9, vcc
	v_cmp_ne_u32_e32 vcc, 0, v4
	v_cndmask_b32_e32 v5, v5, v6, vcc
BB0_6:                                  ; %Flow62
	s_or_saveexec_b64 s[6:7], s[6:7]
	s_xor_b64 exec, exec, s[6:7]
	s_cbranch_execz BB0_8
; %bb.7:
	v_cvt_f32_u32_e32 v4, s2
	v_rcp_iflag_f32_e32 v4, v4
	v_mul_f32_e32 v4, 0x4f800000, v4
	v_cvt_u32_f32_e32 v4, v4
	v_mul_hi_u32 v5, v4, s2
	v_mul_lo_u32 v6, v4, s2
	v_sub_i32_e32 v7, vcc, 0, v6
	v_cmp_eq_u32_e64 s[0:1], 0, v5
	v_cndmask_b32_e64 v5, v6, v7, s[0:1]
	v_mul_hi_u32 v5, v5, v4
	v_add_i32_e32 v6, vcc, v5, v4
	v_subrev_i32_e32 v4, vcc, v5, v4
	v_cndmask_b32_e64 v4, v4, v6, s[0:1]
	v_mul_hi_u32 v4, v4, v3
	v_mul_lo_u32 v5, v4, s2
	v_add_i32_e32 v6, vcc, 1, v4
	v_add_i32_e32 v7, vcc, -1, v4
	v_cmp_ge_u32_e32 vcc, v3, v5
	v_sub_i32_e64 v3, s[0:1], v3, v5
	v_cmp_le_u32_e64 s[0:1], s2, v3
	s_and_b64 s[0:1], s[0:1], vcc
	v_cndmask_b32_e64 v3, v4, v6, s[0:1]
	v_cndmask_b32_e32 v5, v7, v3, vcc
BB0_8:
	s_or_b64 exec, exec, s[6:7]
	v_lshlrev_b32_e32 v3, 4, v5
	v_lshlrev_b32_e32 v2, 4, v2
	v_mov_b32_e32 v9, s23
	v_mov_b32_e32 v8, 0
	v_add_i32_e32 v7, vcc, v3, v1
	v_add_i32_e32 v6, vcc, v2, v0
	v_mul_lo_u32 v2, v7, s13
	v_add_i32_e32 v4, vcc, v2, v6
	v_ashrrev_i32_e32 v5, 31, v4
	v_lshl_b64 v[2:3], v[4:5], 2
	v_add_i32_e32 v2, vcc, s22, v2
	v_addc_u32_e32 v3, vcc, v9, v3, vcc
	s_cmp_lt_i32 s14, -14
	flat_store_dword v[2:3], v8
	s_cbranch_scc1 BB0_51
; %bb.9:
	s_add_i32 s7, s14, -1
	v_cmp_gt_i32_e64 s[0:1], s12, v7
	v_lshlrev_b32_e32 v9, 2, v0
	v_lshlrev_b32_e32 v12, 6, v1
	s_movk_i32 s8, 0x400
	v_mul_lo_u32 v10, v7, s14
	v_cmp_gt_i32_e64 s[2:3], s13, v6
	s_mov_b32 s5, 0
	s_mov_b32 s6, 15
	v_mov_b32_e32 v8, 0
	s_ashr_i32 s9, s7, 31
	v_add_i32_e32 v11, vcc, s8, v12
	v_add_i32_e32 v12, vcc, v12, v9
	s_xor_b64 s[0:1], s[0:1], -1
	s_lshr_b32 s8, s9, 28
	v_add_i32_e32 v13, vcc, v11, v9
	s_add_i32 s7, s7, s8
	s_ashr_i32 s7, s7, 4
	s_max_i32 s7, s7, 0
	s_add_i32 s7, s7, 1
	s_xor_b64 s[2:3], s[2:3], -1
	s_branch BB0_11
BB0_10:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_waitcnt lgkmcnt(0)
	s_barrier
	s_add_i32 s5, s5, 1
	s_add_i32 s7, s7, -1
	s_add_i32 s6, s6, 16
	s_cmp_eq_u32 s7, 0
	s_waitcnt lgkmcnt(0)
	s_cbranch_scc1 BB0_51
BB0_11:                                 ; =>This Inner Loop Header: Depth=1
	v_add_i32_e32 v14, vcc, s6, v0
	v_add_i32_e32 v14, vcc, -15, v14
	v_cmp_le_i32_e32 vcc, s14, v14
	s_or_b64 s[8:9], s[0:1], vcc
	s_mov_b32 m0, -1
	s_and_saveexec_b64 s[10:11], s[8:9]
	s_xor_b64 s[8:9], exec, s[10:11]
; %bb.12:                               ;   in Loop: Header=BB0_11 Depth=1
	v_mov_b32_e32 v14, 0
	ds_write_b32 v13, v14
; %bb.13:                               ; %Flow59
                                        ;   in Loop: Header=BB0_11 Depth=1
	s_or_saveexec_b64 s[10:11], s[8:9]
	s_lshl_b32 s8, s5, 4
	s_xor_b64 exec, exec, s[10:11]
	s_cbranch_execz BB0_15
; %bb.14:                               ;   in Loop: Header=BB0_11 Depth=1
	v_add_i32_e32 v14, vcc, s8, v0
	v_mov_b32_e32 v16, s17
	v_add_i32_e32 v14, vcc, v14, v10
	v_ashrrev_i32_e32 v15, 31, v14
	v_lshl_b64 v[14:15], v[14:15], 2
	v_add_i32_e32 v14, vcc, s16, v14
	v_addc_u32_e32 v15, vcc, v16, v15, vcc
	flat_load_dword v14, v[14:15]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	ds_write_b32 v13, v14
BB0_15:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_or_b64 exec, exec, s[10:11]
	v_add_i32_e32 v14, vcc, s6, v1
	v_add_i32_e32 v14, vcc, -15, v14
	v_cmp_le_i32_e32 vcc, s14, v14
	s_or_b64 s[10:11], s[2:3], vcc
	s_mov_b32 m0, -1
	s_and_saveexec_b64 s[22:23], s[10:11]
	s_xor_b64 s[10:11], exec, s[22:23]
; %bb.16:                               ;   in Loop: Header=BB0_11 Depth=1
	v_mov_b32_e32 v14, 0
	ds_write_b32 v12, v14
; %bb.17:                               ; %Flow
                                        ;   in Loop: Header=BB0_11 Depth=1
	s_or_saveexec_b64 s[10:11], s[10:11]
	s_xor_b64 exec, exec, s[10:11]
	s_cbranch_execz BB0_19
; %bb.18:                               ;   in Loop: Header=BB0_11 Depth=1
	v_add_i32_e32 v14, vcc, s8, v1
	v_mov_b32_e32 v16, s19
	v_mul_lo_u32 v14, v14, s13
	v_add_i32_e32 v14, vcc, v14, v6
	v_ashrrev_i32_e32 v15, 31, v14
	v_lshl_b64 v[14:15], v[14:15], 2
	v_add_i32_e32 v14, vcc, s18, v14
	v_addc_u32_e32 v15, vcc, v16, v15, vcc
	flat_load_dword v14, v[14:15]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	ds_write_b32 v12, v14
BB0_19:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_or_b64 exec, exec, s[10:11]
	s_add_i32 s8, s6, -15
	s_waitcnt vmcnt(0) lgkmcnt(0)
	s_barrier
	s_waitcnt lgkmcnt(0)
	s_cmp_ge_i32 s8, s14
	s_mov_b32 m0, -1
	s_cbranch_scc0 BB0_35
; %bb.20:                               ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -14
	s_cmp_lt_i32 s8, s14
	s_cbranch_scc1 BB0_36
BB0_21:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -13
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_37
BB0_22:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -12
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_38
BB0_23:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -11
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_39
BB0_24:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -10
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_40
BB0_25:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -9
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_41
BB0_26:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -8
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_42
BB0_27:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -7
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_43
BB0_28:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -6
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_44
BB0_29:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -5
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_45
BB0_30:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -4
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_46
BB0_31:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -3
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_47
BB0_32:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -2
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_48
BB0_33:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_add_i32 s8, s6, -1
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc0 BB0_49
BB0_34:                                 ;   in Loop: Header=BB0_11 Depth=1
	s_cmp_ge_i32 s6, s14
	s_cbranch_scc1 BB0_10
	s_branch BB0_50
BB0_35:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11
	ds_read_b32 v15, v9
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -14
	s_cmp_lt_i32 s8, s14
	s_cbranch_scc0 BB0_21
BB0_36:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:4
	ds_read_b32 v15, v9 offset:64
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -13
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_22
BB0_37:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:8
	ds_read_b32 v15, v9 offset:128
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -12
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_23
BB0_38:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:12
	ds_read_b32 v15, v9 offset:192
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -11
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_24
BB0_39:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:16
	ds_read_b32 v15, v9 offset:256
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -10
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_25
BB0_40:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:20
	ds_read_b32 v15, v9 offset:320
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -9
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_26
BB0_41:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:24
	ds_read_b32 v15, v9 offset:384
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -8
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_27
BB0_42:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:28
	ds_read_b32 v15, v9 offset:448
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -7
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_28
BB0_43:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:32
	ds_read_b32 v15, v9 offset:512
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -6
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_29
BB0_44:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:36
	ds_read_b32 v15, v9 offset:576
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -5
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_30
BB0_45:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:40
	ds_read_b32 v15, v9 offset:640
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -4
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_31
BB0_46:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:44
	ds_read_b32 v15, v9 offset:704
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -3
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_32
BB0_47:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:48
	ds_read_b32 v15, v9 offset:768
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -2
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_33
BB0_48:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:52
	ds_read_b32 v15, v9 offset:832
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_add_i32 s8, s6, -1
	s_cmp_ge_i32 s8, s14
	s_cbranch_scc1 BB0_34
BB0_49:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:56
	ds_read_b32 v15, v9 offset:896
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_cmp_ge_i32 s6, s14
	s_cbranch_scc1 BB0_10
BB0_50:                                 ;   in Loop: Header=BB0_11 Depth=1
	ds_read_b32 v14, v11 offset:60
	ds_read_b32 v15, v9 offset:960
	s_waitcnt lgkmcnt(0)
	v_mul_f32_e32 v14, v14, v15
	v_add_f32_e32 v8, v14, v8
	s_branch BB0_10
BB0_51:                                 ; %Flow61
	v_cmp_gt_i32_e32 vcc, s12, v7
	v_cmp_gt_i32_e64 s[0:1], s13, v6
	s_and_b64 s[0:1], s[0:1], vcc
	s_and_saveexec_b64 s[2:3], s[0:1]
	s_cbranch_execz BB0_53
; %bb.52:
	v_lshl_b64 v[0:1], v[4:5], 2
	v_mov_b32_e32 v4, s21
	v_add_i32_e32 v0, vcc, s20, v0
	v_addc_u32_e32 v1, vcc, v4, v1, vcc
	flat_load_dword v0, v[0:1]
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v0, s4, v0
	v_mul_f32_e32 v1, s15, v8
	v_add_f32_e32 v0, v1, v0
	flat_store_dword v[2:3], v0
BB0_53:
	s_endpgm
.Lfunc_end0:
	.size	gemm, .Lfunc_end0-gemm
                                        ; -- End function
	.section	.AMDGPU.csdata
; Kernel info:
; codeLenInByte = 2924
; NumSgprs: 26
; NumVgprs: 18
; ScratchSize: 0
; MemoryBound: 0
; FloatMode: 240
; IeeeMode: 1
; LDSByteSize: 2048 bytes/workgroup (compile time only)
; SGPRBlocks: 3
; VGPRBlocks: 4
; NumSGPRsForWavesPerEU: 26
; NumVGPRsForWavesPerEU: 18
; Occupancy: 10
; WaveLimiterHint : 1
; COMPUTE_PGM_RSRC2:USER_SGPR: 8
; COMPUTE_PGM_RSRC2:TRAP_HANDLER: 0
; COMPUTE_PGM_RSRC2:TGID_X_EN: 1
; COMPUTE_PGM_RSRC2:TGID_Y_EN: 1
; COMPUTE_PGM_RSRC2:TGID_Z_EN: 0
; COMPUTE_PGM_RSRC2:TIDIG_COMP_CNT: 1
	.text
	.protected	gemm_old        ; -- Begin function gemm_old
	.globl	gemm_old
	.p2align	8
	.type	gemm_old,@function
	.amdgpu_hsa_kernel gemm_old
gemm_old:                               ; @gemm_old
gemm_old$local:
	.amd_kernel_code_t
		amd_code_version_major = 1
		amd_code_version_minor = 2
		amd_machine_kind = 1
		amd_machine_version_major = 7
		amd_machine_version_minor = 0
		amd_machine_version_stepping = 0
		kernel_code_entry_byte_offset = 256
		kernel_code_prefetch_byte_size = 0
		granulated_workitem_vgpr_count = 2
		granulated_wavefront_sgpr_count = 3
		priority = 0
		float_mode = 240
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
		is_xnack_enabled = 1
		workitem_private_segment_byte_size = 0
		workgroup_group_segment_byte_size = 0
		gds_segment_byte_size = 0
		kernarg_segment_byte_size = 112
		workgroup_fbarrier_count = 0
		wavefront_sgpr_count = 26
		workitem_vgpr_count = 10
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
	s_load_dword s10, s[4:5], 0x1
	s_load_dwordx4 s[12:15], s[6:7], 0x0
	s_load_dwordx4 s[0:3], s[6:7], 0xe
	s_waitcnt lgkmcnt(0)
	s_and_b32 s1, s10, 0xffff
	s_lshr_b32 s3, s10, 16
	s_mul_i32 s8, s8, s1
	s_mul_i32 s9, s9, s3
	s_add_i32 s0, s0, s8
	s_add_i32 s1, s2, s9
	v_add_i32_e32 v0, vcc, s0, v0
	v_add_i32_e32 v1, vcc, s1, v1
	v_cmp_gt_i32_e32 vcc, s12, v1
	v_cmp_gt_i32_e64 s[0:1], s13, v0
	s_and_b64 s[0:1], s[0:1], vcc
	s_and_saveexec_b64 s[2:3], s[0:1]
	s_cbranch_execz BB1_5
; %bb.1:
	s_load_dword s0, s[6:7], 0x4
	s_load_dwordx8 s[16:23], s[6:7], 0x6
	s_cmp_lt_i32 s14, 1
	v_mov_b32_e32 v2, 0
	s_cbranch_scc1 BB1_4
; %bb.2:
	v_mul_lo_u32 v2, s14, v1
	s_waitcnt lgkmcnt(0)
	v_mov_b32_e32 v5, s17
	v_ashrrev_i32_e32 v3, 31, v2
	v_lshl_b64 v[3:4], v[2:3], 2
	v_add_i32_e32 v3, vcc, s16, v3
	v_addc_u32_e32 v4, vcc, v5, v4, vcc
	v_mov_b32_e32 v2, 0
	s_mov_b32 s1, s14
	v_mov_b32_e32 v5, v0
BB1_3:                                  ; =>This Inner Loop Header: Depth=1
	flat_load_dword v8, v[3:4]
	v_ashrrev_i32_e32 v6, 31, v5
	v_mov_b32_e32 v9, s19
	s_add_i32 s1, s1, -1
	v_lshl_b64 v[6:7], v[5:6], 2
	v_add_i32_e32 v6, vcc, s18, v6
	v_addc_u32_e32 v7, vcc, v9, v7, vcc
	flat_load_dword v6, v[6:7]
	v_add_i32_e32 v5, vcc, s13, v5
	s_cmp_eq_u32 s1, 0
	s_waitcnt vmcnt(1) lgkmcnt(1)
	v_mul_f32_e32 v7, s15, v8
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v6, v7, v6
	v_add_f32_e32 v2, v6, v2
	v_add_i32_e32 v3, vcc, 4, v3
	v_addc_u32_e32 v4, vcc, 0, v4, vcc
	s_cbranch_scc0 BB1_3
BB1_4:                                  ; %Flow34
	v_mul_lo_u32 v1, v1, s13
	s_waitcnt lgkmcnt(0)
	v_mov_b32_e32 v4, s21
	v_add_i32_e32 v0, vcc, v1, v0
	v_ashrrev_i32_e32 v1, 31, v0
	v_lshl_b64 v[0:1], v[0:1], 2
	v_add_i32_e32 v3, vcc, s20, v0
	v_addc_u32_e32 v4, vcc, v4, v1, vcc
	flat_load_dword v3, v[3:4]
	v_mov_b32_e32 v4, s23
	s_waitcnt vmcnt(0) lgkmcnt(0)
	v_mul_f32_e32 v3, s0, v3
	v_add_f32_e32 v2, v3, v2
	v_add_i32_e32 v0, vcc, s22, v0
	v_addc_u32_e32 v1, vcc, v4, v1, vcc
	flat_store_dword v[0:1], v2
BB1_5:
	s_endpgm
.Lfunc_end1:
	.size	gemm_old, .Lfunc_end1-gemm_old
                                        ; -- End function
	.section	.AMDGPU.csdata
; Kernel info:
; codeLenInByte = 312
; NumSgprs: 26
; NumVgprs: 10
; ScratchSize: 0
; MemoryBound: 0
; FloatMode: 240
; IeeeMode: 1
; LDSByteSize: 0 bytes/workgroup (compile time only)
; SGPRBlocks: 3
; VGPRBlocks: 2
; NumSGPRsForWavesPerEU: 26
; NumVGPRsForWavesPerEU: 10
; Occupancy: 10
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
	.amd_amdgpu_isa "amdgcn-amd-amdhsa--gfx700"
	.amd_amdgpu_hsa_metadata
---
Version:         [ 1, 0 ]
Kernels:
  - Name:            gemm
    SymbolName:      'gemm@kd'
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
      - Name:            n
        TypeName:        int
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       I32
        AccQual:         Default
      - Name:            k
        TypeName:        int
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       I32
        AccQual:         Default
      - Name:            alpha
        TypeName:        float
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       F32
        AccQual:         Default
      - Name:            beta
        TypeName:        float
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       F32
        AccQual:         Default
      - Name:            a
        TypeName:        'float*'
        Size:            8
        Align:           8
        ValueKind:       GlobalBuffer
        ValueType:       F32
        AddrSpaceQual:   Global
        AccQual:         Default
        IsConst:         true
      - Name:            b
        TypeName:        'float*'
        Size:            8
        Align:           8
        ValueKind:       GlobalBuffer
        ValueType:       F32
        AddrSpaceQual:   Global
        AccQual:         Default
        IsConst:         true
      - Name:            c
        TypeName:        'float*'
        Size:            8
        Align:           8
        ValueKind:       GlobalBuffer
        ValueType:       F32
        AddrSpaceQual:   Global
        AccQual:         Default
        IsConst:         true
      - Name:            d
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
      KernargSegmentSize: 112
      GroupSegmentFixedSize: 2048
      PrivateSegmentFixedSize: 0
      KernargSegmentAlign: 8
      WavefrontSize:   64
      NumSGPRs:        26
      NumVGPRs:        18
      MaxFlatWorkGroupSize: 256
      IsXNACKEnabled:  true
  - Name:            gemm_old
    SymbolName:      'gemm_old@kd'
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
      - Name:            n
        TypeName:        int
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       I32
        AccQual:         Default
      - Name:            k
        TypeName:        int
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       I32
        AccQual:         Default
      - Name:            alpha
        TypeName:        float
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       F32
        AccQual:         Default
      - Name:            beta
        TypeName:        float
        Size:            4
        Align:           4
        ValueKind:       ByValue
        ValueType:       F32
        AccQual:         Default
      - Name:            a
        TypeName:        'float*'
        Size:            8
        Align:           8
        ValueKind:       GlobalBuffer
        ValueType:       F32
        AddrSpaceQual:   Global
        AccQual:         Default
        IsConst:         true
      - Name:            b
        TypeName:        'float*'
        Size:            8
        Align:           8
        ValueKind:       GlobalBuffer
        ValueType:       F32
        AddrSpaceQual:   Global
        AccQual:         Default
        IsConst:         true
      - Name:            c
        TypeName:        'float*'
        Size:            8
        Align:           8
        ValueKind:       GlobalBuffer
        ValueType:       F32
        AddrSpaceQual:   Global
        AccQual:         Default
        IsConst:         true
      - Name:            d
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
      KernargSegmentSize: 112
      GroupSegmentFixedSize: 0
      PrivateSegmentFixedSize: 0
      KernargSegmentAlign: 8
      WavefrontSize:   64
      NumSGPRs:        26
      NumVGPRs:        10
      MaxFlatWorkGroupSize: 256
      IsXNACKEnabled:  true
...

	.end_amd_amdgpu_hsa_metadata
