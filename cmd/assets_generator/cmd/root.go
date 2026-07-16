/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/siredmar/mdcii-engine/internal/anno1602/cod"
	buildingsCod "github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
	files "github.com/siredmar/mdcii-engine/internal/anno1602/fs"
	"github.com/siredmar/mdcii-engine/internal/anno1602/graphics/bsh"
	haeusercache "github.com/siredmar/mdcii-engine/internal/asset/anno1602/buildings"
	"github.com/siredmar/mdcii-engine/internal/asset/anno1602/cachepath"
	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/spf13/viper"
)

var cfgFile string

var (
	outputDir     string
	inputDir      string
	buildingsPath string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use: "assets_generator",
	Run: func(cmd *cobra.Command, args []string) {
		f, err := files.New(inputDir)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		haeuserCodPath, err := f.FindPathForFile("haeuser.cod")
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		haeuserCod, err := cod.NewCodWithResolver(f, haeuserCodPath, true)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		err = haeuserCod.Parse()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		buildings, err := buildingsCod.NewBuildings(haeuserCod)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		// The original game ships three tilesets, one per zoom level, each in its
		// own directory with a differently sized stadtfld.bsh: GFX (64x32, the
		// large default), MGFX (32x16, medium) and SGFX (16x8, small). We build a
		// separate texture atlas per tileset so the engine can switch between them.
		//
		// The lookup uses a leading "/" so the "gfx/" search does not also match
		// "mgfx/" or "sgfx/" via substring.
		tilesets := []struct {
			name      string // atlas name / bundled file prefix
			bshSearch string // path fragment locating that tileset's stadtfld.bsh
			tileW     int
			tileH     int
		}{
			{name: "gfx-stadtfld", bshSearch: "/gfx/stadtfld.bsh", tileW: 64, tileH: 32},
			{name: "mgfx-stadtfld", bshSearch: "/mgfx/stadtfld.bsh", tileW: 32, tileH: 16},
			{name: "sgfx-stadtfld", bshSearch: "/sgfx/stadtfld.bsh", tileW: 16, tileH: 8},
		}

		for _, ts := range tilesets {
			bshPath, err := f.FindPathForFile(ts.bshSearch)
			if err != nil {
				fmt.Printf("skipping %s: %v\n", ts.name, err)
				continue
			}
			stadtfldBsh, err := bsh.NewPng(bsh.WithFile(bshPath), bsh.WithConvertAll())
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			tsAtlas, err := atlas.New(4096, 4096, buildings,
				atlas.WithOutputDir(outputDir),
				atlas.WithName(ts.name),
				atlas.WithImages(stadtfldBsh),
				atlas.WithTileSize(ts.tileW, ts.tileH),
			)
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			if err := tsAtlas.Export(); err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			fmt.Printf("generated atlas %s (%dx%d tiles) from %s\n", ts.name, ts.tileW, ts.tileH, bshPath)
		}

		buildingCatalogPath := filepath.Join(outputDir, haeusercache.Filename)
		if err := haeusercache.Write(buildingCatalogPath, buildings); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Cobra also supports local flags, which will only run
	// when this action is called directly.

	rootCmd.Flags().StringVarP(&inputDir, "dir", "d", ".", "Game directory")
	rootCmd.Flags().StringVarP(&outputDir, "output", "o", defaultOutputDir(), "Output directory")
}

func defaultOutputDir() string {
	dir, err := cachepath.CacheDir()
	if err != nil {
		return "assets/"
	}
	return dir
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		fmt.Println("Using config file:", viper.ConfigFileUsed())
	}
}
