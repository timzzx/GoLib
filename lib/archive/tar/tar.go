package main

import (
	"archive/tar"
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	// 1.创建需要压缩的测试文件
	err := createFliles()
	if err != nil {
		fmt.Println("❌失败原因:", err)
		return
	}
	fmt.Println("✅创建文件成功")

	// 4.清理文件
	defer RemoveAll()

	// 2.归档文件
	err = tarCreateAll()
	if err != nil {
		fmt.Println("❌文件归档失败", err)
		return
	}
	fmt.Println("✅归档文件成功")

	// 3.读取归档文件
	err = tarReadAll()
	if err != nil {
		fmt.Println("❌文件归档读取失败", err)
		return
	}

}

// 读取归档文件
func tarReadAll() error {
	// 获取根路径
	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("❌获取根目录失败:%w", err)
	}
	file, err := os.Open(root + "/temp/temp.tar")
	if err != nil {
		return fmt.Errorf("tar读失败：%w", err)
	}

	defer file.Close()

	tr := tar.NewReader(file)

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("tar读取失败：%w", err)
		}
		targetPath := filepath.Join(root+"/temp/tars", hdr.Name)

		switch hdr.Typeflag {
		case tar.TypeDir:
			// 创建目录
			if err := os.MkdirAll(targetPath, os.FileMode(hdr.Mode)); err != nil {
				return err
			}
			fmt.Printf("创建目录: %s\n", hdr.Name)

		case tar.TypeReg:
			// 创建文件
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return err
			}

			outFile, err := os.Create(targetPath)
			if err != nil {
				return err
			}

			if err := outFile.Chmod(os.FileMode(hdr.Mode)); err != nil {
				outFile.Close()
				return err
			}

			_, err = io.Copy(outFile, tr)
			outFile.Close()
			if err != nil {
				return err
			}
			fmt.Printf("提取文件: %s (%d bytes)\n", hdr.Name, hdr.Size)

		case tar.TypeSymlink:
			// 创建符号链接
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return err
			}
			if err := os.Symlink(hdr.Linkname, targetPath); err != nil {
				return err
			}
			fmt.Printf("符号链接: %s -> %s\n", hdr.Name, hdr.Linkname)

		default:
			fmt.Printf("跳过不支持的类型 [%c]: %s\n", hdr.Typeflag, hdr.Name)
		}

	}

	return nil
}

// 归档文件
func tarCreateAll() error {
	// 获取根路径
	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("❌获取根目录失败:%w", err)
	}
	src := root + "/temp/tar/"
	file, err := os.Create(root + "/temp/temp.tar")
	defer file.Close()
	if err != nil {
		return fmt.Errorf("创建tar文件失败：%w", err)
	}
	tw := tar.NewWriter(file)
	defer tw.Close()

	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relPath, _ := filepath.Rel(src, path)
		header, _ := tar.FileInfoHeader(info, "")
		header.Name = relPath

		tw.WriteHeader(header)

		if !info.IsDir() {
			f, _ := os.Open(path)
			io.Copy(tw, f)
			f.Close()
		}
		return nil
	})
}

// 清理文件
func RemoveAll() {
	fmt.Println("输入回车清理测试文件...")
	reader := bufio.NewReader(os.Stdin)
	_, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("清理获取参数失败失败")
		return
	}
	// 获取根路径
	root, err := os.Getwd()
	if err != nil {
		fmt.Println("❌获取根目录失败:", err)
		return
	}
	err = os.RemoveAll(root + "/temp")
	if err != nil {
		fmt.Println("❌删除文件失败:", err)
		return
	}
	fmt.Println("✅测试文件清除成功")
}

// 创建测试文件
func createFliles() error {
	// 文件夹
	dirs := []string{
		"/temp/tar/d1",
		"/temp/tar/d2",
		"/temp/tar/d3",
	}

	// 文件
	files := []string{
		"/temp/tar/d1/1.txt",
		"/temp/tar/d2/2.txt",
		"/temp/tar/d3/3.txt",
	}

	// 文件内容
	content := "test"

	// 获取根路径
	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("❌获取根目录失败:%w", err)
	}

	// 创建文件夹
	for _, dir := range dirs {
		err := os.MkdirAll(root+dir, 0755)
		if err != nil {
			return fmt.Errorf("❌目录%s创建失败:%w", dir, err)
		}
	}

	// 创建文件
	for _, file := range files {
		f, err := os.Create(root + file)
		defer f.Close()
		if err != nil {
			return fmt.Errorf("❌文件%s创建失败:%w", file, err)
		}
		_, err = f.WriteString(content)
		if err != nil {
			return fmt.Errorf("❌文件%s内容填充失败:%w", file, err)
		}
	}

	return nil

}
