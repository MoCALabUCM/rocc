__kernel void gemm(const __global float *a, const __global float *b,
                   __global float *c, float alpha, float beta, int m,  int n, int k
                   ) {
  const int TILE_SIZE = 16;
  __local float subTileM[TILE_SIZE][TILE_SIZE];
  __local float subTileN[TILE_SIZE][TILE_SIZE];

  int bx = get_global_id(0) / get_local_size(0);
  int by = get_global_id(1) / get_local_size(1);
  int tx = get_local_id(0);
  int ty = get_local_id(1);

  int Row = by * TILE_SIZE + ty;
  int Col = bx * TILE_SIZE + tx;

  c[Row * n + Col] = 0;
  float Pvalue = 0;
  for (int i = 0; i < ((k - 1) / TILE_SIZE + 1); i++) {
    // printf("Row %d, Col %d, Tile %d\n", Row, Col, i);
    int curL = Row * k + i * TILE_SIZE + tx;
    int curR = (i * TILE_SIZE + ty) * n + Col;

    if (i * TILE_SIZE + tx < k && Row < m) {
      subTileM[ty][tx] = a[curL];
    } else {
      subTileM[ty][tx] = 0.0;
    }

    if (i * TILE_SIZE + ty < k && Col < n) {
      subTileN[ty][tx] = b[curR];
    } else {
      subTileN[ty][tx] = 0.0;
    }

    barrier(CLK_LOCAL_MEM_FENCE);
    for (int j = 0; j < TILE_SIZE; j++) {
      if (j + TILE_SIZE * i < k) {
        Pvalue += subTileM[ty][j] * subTileN[j][tx];
      }
    }
    barrier(CLK_LOCAL_MEM_FENCE);
  }

  if (Row < m && Col < n) {
    c[Row * n + Col] = Pvalue;
  }
}