! G1 and G2. The usual Go compiler builds G2 too, and both have to write the same
program stage_2
  use fortseed_language, only: needs, test_stage
  use fortseed_tools, only: next_processor, run
  implicit none
  character(len=:), allocatable :: usual

  usual = ''
  if (needs('go')) then
    call run('mkdir -p build && go build -o build/host-g2 g2.go host.go')
    usual = 'build/host-g2'
  end if
  do while (next_processor())
    call test_stage('g1', 'g2', 'g2.go', 'go', usual)
  end do
end program stage_2
