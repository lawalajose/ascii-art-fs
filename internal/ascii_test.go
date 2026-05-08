package internal

import (
	"os"
	"testing"
)

func TestAsciiArtOutput(testing *testing.T) {
	_ = os.Chdir("../")
	type args struct {
		sentence   string
		bannerFile string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "test1",
			args: args{
				sentence:   "123 -> \"#$%@",
				bannerFile: "thinkertoy",
			},
			want: `                                    o o         | |               
  0    --  o-o            o         | |  | |   -O-O-      O   o   
 /|   o  o    |            \            -O-O- o | |   o  /   / \  
o |     /   oo              O            | |   -O-O-    /   o O-o 
  |    /      |       o-o  /            -O-O-   | | o  /  o  \    
o-o-o o--o o-o            o              | |   -O-O-  O       o-  
                                                | |               
                                                                  
`,
		},{
			name: "test2",
			args: args{
				sentence:   "Hello There!",
				bannerFile: "shadow",
			},
			want: `                                                                                         
_|    _|          _| _|                _|_|_|_|_| _|                                  _| 
_|    _|   _|_|   _| _|   _|_|             _|     _|_|_|     _|_|   _|  _|_|   _|_|   _| 
_|_|_|_| _|_|_|_| _| _| _|    _|           _|     _|    _| _|_|_|_| _|_|     _|_|_|_| _| 
_|    _| _|       _| _| _|    _|           _|     _|    _| _|       _|       _|          
_|    _|   _|_|_| _| _|   _|_|             _|     _|    _|   _|_|_| _|         _|_|_| _| 
                                                                                         
                                                                                         
`,},
	}
	for _, tt := range tests {
		if got := AsciiArtFs(tt.args.sentence, tt.args.bannerFile); got != tt.want {
			testing.Errorf("AsciiArtOutput() = %v, want %v", got, tt.want)
		}
	}
}			