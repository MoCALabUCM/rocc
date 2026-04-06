__kernel void fused_mlp(
    int m,      // number of rows in input A and output D
    int k1,     // number of columns in A (input feature dimension)
    int n1,     // hidden layer size (columns of W1, rows of W2)
    int n2,     // number of output neurons (columns of D)
    float alpha1, float beta1, // scaling factors for hidden computation
    float alpha2, float beta2, // scaling factors for output computation
    __global const float* A,       // Input matrix A, size: m x k1
    __global const float* W1,      // Weight matrix for hidden layer, size: k1 x n1
    __global const float* bias1,   // Bias for hidden layer, size: m x n1
    __global const float* W2,      // Weight matrix for output layer, size: n1 x n2
    __global const float* bias2,   // Bias for output layer, size: m x n2
    __global float* D)             // Output matrix D, size: m x n2
{
    const int TILE_SIZE = 16; // Size of the tile for local memory

    int global_row = get_global_id(1);
    int global_col = get_global_id(0);
    
    // Local indices within the work-group.
    int local_row = get_local_id(1);
    int local_col = get_local_id(0);
    
    // Declare a 2D __local array at the outermost scope.
    // Each row of the tile holds hidden activations corresponding to a work-item row.
    __local float hiddenTile[TILE_SIZE][TILE_SIZE];
    
    // Accumulator for the output.
    float sumD = 0.0f;
    
    // Process the hidden dimension (n1) in tiles.
    // Each tile covers TILE_SIZE hidden neurons.
    for (int t = 0; t < (n1 + TILE_SIZE - 1) / TILE_SIZE; t++) {
        for (int q_local = 0; q_local < TILE_SIZE; q_local++) {
            int q = t * TILE_SIZE + q_local;  // actual hidden neuron index
            float dot = 0.0f;
            for (int p = 0; p < k1; p++) {
                dot += A[global_row * k1 + p] * W1[p * n1 + q];
            }

            hiddenTile[local_row][q_local] =  dot;
        }

        barrier(CLK_LOCAL_MEM_FENCE);
        

        for (int q_local = 0; q_local < TILE_SIZE; q_local++) {
            int q = t * TILE_SIZE + q_local;
            if (q < n1) {
                // Multiply the hidden activation with the corresponding weight from W2.
                sumD += hiddenTile[local_row][q_local] * W2[q * n2 + global_col];
            }
        }

        // Synchronize before processing the next tile iteration.
        barrier(CLK_LOCAL_MEM_FENCE);
    }
    

    D[global_row * n2 + global_col] = alpha2 * sumD + beta2 * bias2[global_row * n2 + global_col];
}